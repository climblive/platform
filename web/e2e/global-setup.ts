import { createHash, randomBytes } from "node:crypto";
import { chromium, expect, request } from "@playwright/test";
import config from "../packages/lib/src/config.json";

export default async function globalSetup() {
  const username = process.env.E2E_ADMIN_USERNAME;
  const password = process.env.E2E_ADMIN_PASSWORD;
  if (!username || !password) {
    throw new Error("E2E_ADMIN_USERNAME and E2E_ADMIN_PASSWORD must be set");
  }

  const cognitoURL = "https://clmb.auth.eu-west-1.amazoncognito.com";
  const redirectURI = "http://localhost:5173/admin";
  const verifier = randomBytes(32).toString("base64url");
  const state = randomBytes(32).toString("base64url");
  const params = new URLSearchParams({
    response_type: "code",
    client_id: config.COGNITO_CLIENT_ID,
    redirect_uri: redirectURI,
    code_challenge: createHash("sha256").update(verifier).digest("base64url"),
    code_challenge_method: "S256",
    state,
  });

  const browser = await chromium.launch();
  const api = await request.newContext();
  try {
    const page = await browser.newPage();
    await page.goto(`${cognitoURL}/login?${params}`);
    await page.locator('input[name="username"]:visible').fill(username);
    await page.locator('input[name="password"]:visible').fill(password);
    const callbackRequest = page.waitForRequest(`${redirectURI}?*`);
    await page.locator('input[name="signInSubmitButton"]:visible').click();

    const callback = new URL((await callbackRequest).url()).searchParams;
    expect(callback.get("state")).toBe(state);
    const code = callback.get("code");
    if (!code) {
      throw new Error("Cognito did not return an authorization code");
    }

    const response = await api.post(`${cognitoURL}/oauth2/token`, {
      form: {
        grant_type: "authorization_code",
        client_id: config.COGNITO_CLIENT_ID,
        redirect_uri: redirectURI,
        code_verifier: verifier,
        code,
      },
    });
    await expect(response).toBeOK();
    const { access_token } = await response.json();
    expect(access_token).toEqual(expect.any(String));
    process.env.E2E_ADMIN_ACCESS_TOKEN = access_token;
    const claims = JSON.parse(
      Buffer.from(access_token.split(".")[1], "base64url").toString(),
    );
    expect(claims.username).toEqual(expect.any(String));
    process.env.E2E_ADMIN_COGNITO_USERNAME = claims.username;
  } finally {
    await api.dispose();
    await browser.close();
  }
}
