import { sampleClock } from "./sample-clock";
import axios from "axios";
import { expect } from "@playwright/test";
import { randomUUID } from "node:crypto";

export async function createSamples(
  baseURL: string,
  seed: (sql: string) => Promise<void>,
) {
  const competition = randomUUID();
  const attempts = randomUUID();
  const codes = {
    albert: "ABCD2345",
    dwight: "BCDE3456",
    michael: "CDEF4567",
    pam: "DEFG5678",
    andy: "EFGH6789",
    jim: "FGHJ7892",
  };
  const info =
    "<strong>Lorem ipsum</strong> dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua. Ut enim ad minim veniam, quis nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat. Duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu fugiat nulla pariatur. Excepteur sint occaecat cupidatat non proident, sunt in culpa qui officia deserunt mollit anim id est laborum.";
  const literal = (value: string) =>
    `CONVERT(0x${Buffer.from(value).toString("hex")} USING utf8mb4)`;
  const colors = ["#ef4444", "#f97316", "#84cc16", "#0ea5e9", "#8b5cf6"];
  const problems = colors.map(
    (color, index) =>
      `(${index + 1}, 1, '${competition}', '${index + 1}', '${color}', 1, 1, ${(index + 1) * 10}, ${(index + 1) * 20}, ${(index + 1) * 100}, ${index < 4 ? 10 : 0})`,
  );
  const tickets = [
    [competition, 1, codes.albert, "1"],
    [competition, 2, codes.dwight, "NULL"],
    [competition, 3, codes.michael, "2"],
    [competition, 4, codes.pam, "NULL"],
    [competition, 5, codes.andy, "NULL"],
    [attempts, 1, codes.jim, "3"],
  ].map(
    ([id, number, code, competitor]) =>
      `('${randomUUID()}', ${number}, '${id}', '${code}', ${competitor}, ${competitor === "NULL" ? "NULL" : "UTC_TIMESTAMP()"})`,
  );
  await seed(`START TRANSACTION;
    INSERT INTO organizer (id, name) VALUES (1, 'Test Organizer');
    INSERT INTO competition (id, organizer_id, name, description, location, country, qualifying_problems, finalists, use_points, grace_period, name_retention_time, created, info) VALUES
      ('${competition}', 1, 'World Testing Championships', 'The world''s number one competition for testing', 'On the web', 'AQ', 10, 7, 1, 5, 20160, UTC_TIMESTAMP(), ${literal(info)}),
      ('${attempts}', 1, 'World Attempts Championships', 'A competition scored by tops, zones and attempts', 'On the web', 'AQ', 0, 0, 0, 5, 20160, UTC_TIMESTAMP(), NULL);
    INSERT INTO category (id, organizer_id, competition_id, name, description, time_begin, time_end) VALUES
      (1, 1, '${competition}', 'Males', '16 years and older', ${literal(sampleClock.timeBegin.slice(0, 19).replace("T", " "))}, ${literal(sampleClock.timeEnd.slice(0, 19).replace("T", " "))}),
      (2, 1, '${competition}', 'Females', '16 years and older', ${literal(sampleClock.timeBegin.slice(0, 19).replace("T", " "))}, ${literal(sampleClock.timeEnd.slice(0, 19).replace("T", " "))}),
      (3, 1, '${attempts}', 'Open', NULL, ${literal(sampleClock.timeBegin.slice(0, 19).replace("T", " "))}, ${literal(sampleClock.timeEnd.slice(0, 19).replace("T", " "))});
    INSERT INTO competitor (id, organizer_id, competition_id, category_id, registration_code, name, entered) VALUES
      (1, 1, '${competition}', 1, '${codes.albert}', 'Albert Einstein', UTC_TIMESTAMP()),
      (2, 1, '${competition}', 1, '${codes.michael}', 'Michael Scott', UTC_TIMESTAMP()),
      (3, 1, '${attempts}', 3, '${codes.jim}', 'Jim Halpert', UTC_TIMESTAMP());
    INSERT INTO ticket (id, number, competition_id, registration_code, competitor_id, claimed_at) VALUES ${tickets.join(",")};
    INSERT INTO problem (id, organizer_id, competition_id, label, hold_color_primary, zone_1_enabled, zone_2_enabled, points_zone_1, points_zone_2, points_top, flash_bonus) VALUES
      ${problems.join(",")},
      (6, 1, '${attempts}', '1', '#ef4444', 1, 1, 0, 0, 0, 0);
    INSERT INTO tick (organizer_id, competition_id, competitor_id, problem_id, revision, zone_1, attempts_zone_1, zone_2, attempts_zone_2, top, attempts_top)
      VALUES (1, '${competition}', 1, 1, 1, 1, 999, 1, 999, 1, 999);
    COMMIT;`);

  const api = axios.create({
    baseURL: new URL("/api", baseURL).href,
    timeout: 30_000,
  });
  await expect
    .poll(
      async () => {
        const response = await api.get("/competitors/1/points", {
          headers: { Authorization: `Regcode ${codes.albert}` },
          validateStatus: (status) => [200, 404, 503].includes(status),
        });
        return response.status === 200 ? response.data.length : 0;
      },
      { timeout: 30_000 },
    )
    .toBe(5);
  return {
    codes,
    categories: { males: { id: 1 }, females: { id: 2 }, open: { id: 3 } },
  };
}
