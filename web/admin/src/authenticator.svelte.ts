import configData from "@climblive/lib/config.json";
import {
  currentIdentityQueryOptions,
  sessionActions,
  resolveCurrentIdentity,
  myScorecardsQueryOptions,
} from "@climblive/lib/queries";
import { base64UrlEncode } from "@climblive/lib/utils";
import type { QueryClient } from "@tanstack/svelte-query";
import { isAxiosError } from "axios";
import { exchangeCode } from "./utils/cognito";

const checkSessionInterval = 60 * 1_000;

export class Authenticator {
  private authenticated = $state(false);
  private timer: ReturnType<typeof setInterval> | undefined;
  private generation = 0;
  private actions;
  public errorMessage = $state<string>();

  constructor(private queryClient: QueryClient) {
    this.actions = sessionActions(queryClient);
    this.clearLegacyLogin();
  }

  public isAuthenticated = () => this.authenticated;

  public authenticate = async () => {
    const query = new URLSearchParams(location.search);
    const code = query.get("code");
    const state = query.get("state");
    try {
      if (code !== null) {
        history.replaceState(null, "", location.pathname);
        const { access_token } = await exchangeCode(code, state);
        const current = await resolveCurrentIdentity(this.queryClient);
        if (current && !current.email) {
          const scorecards = await this.queryClient.fetchQuery(
            myScorecardsQueryOptions(),
          );
          if (
            scorecards.length > 0 &&
            !window.confirm(
              "Signing in replaces this device’s anonymous session. Its scorecard access will not transfer to your named account. Your results remain, but organizer-assisted recovery will be needed to restore access. Continue?",
            )
          ) {
            this.errorMessage =
              "Sign-in canceled. Your anonymous scorecard access has been kept on this device.";
            return;
          }
        }
        await this.actions.signIn(access_token);
        this.queryClient.clear();
      }
      await this.refreshIdentity();
      this.startKeepAlive();
    } catch (error) {
      this.authenticated = false;
      this.errorMessage =
        isAxiosError(error) &&
        error.response?.data?.code === "identity_import_required"
          ? "Your account has not been migrated yet. Contact ClimbLive support to import your verified Cognito email and existing access."
          : "Sign-in could not be completed. Please try again.";
    }
  };

  private refreshIdentity = async () => {
    const generation = this.generation;
    try {
      const identity = await this.queryClient.fetchQuery(
        currentIdentityQueryOptions(),
      );
      if (generation === this.generation) {
        this.authenticated = identity.email !== undefined;
      }
    } catch (error) {
      if (
        isAxiosError(error) &&
        [401, 403].includes(error.response?.status ?? 0)
      ) {
        if (generation === this.generation) {
          this.authenticated = false;
          this.queryClient.clear();
        }
        return;
      }
      throw error;
    }
  };

  public startKeepAlive = () => {
    this.stopKeepAlive();
    if (!this.authenticated) {
      return;
    }
    this.timer = setInterval(() => {
      void this.refreshIdentity().catch(() => undefined);
    }, checkSessionInterval);
  };

  public stopKeepAlive = () => {
    clearInterval(this.timer);
    this.timer = undefined;
  };

  public redirectLogin = async () => {
    this.clearLegacyLogin();
    const verifier = randomUrlSafeValue();
    const hash = await crypto.subtle.digest(
      "SHA-256",
      new TextEncoder().encode(verifier),
    );
    const state = randomUrlSafeValue();
    sessionStorage.setItem("oauth_code_verifier", verifier);
    sessionStorage.setItem("oauth_state", state);
    const params = new URLSearchParams({
      response_type: "code",
      client_id: configData.COGNITO_CLIENT_ID,
      redirect_uri: window.location.origin + "/admin",
      code_challenge: base64UrlEncode(
        String.fromCharCode(...new Uint8Array(hash)),
      ),
      code_challenge_method: "S256",
      state,
    });
    window.location.href = `https://clmb.auth.eu-west-1.amazoncognito.com/login?${params}`;
  };

  public logout = async () => {
    this.generation++;
    this.stopKeepAlive();
    this.clearLegacyLogin();
    sessionStorage.removeItem("oauth_code_verifier");
    sessionStorage.removeItem("oauth_state");
    await this.actions.logout();
    this.authenticated = false;
    this.queryClient.clear();
    localStorage.removeItem("organizerId");
    const redirectUri = encodeURIComponent(window.location.origin + "/admin");
    window.location.href = `https://clmb.auth.eu-west-1.amazoncognito.com/logout?client_id=${configData.COGNITO_CLIENT_ID}&logout_uri=${redirectUri}`;
  };

  private clearLegacyLogin = () => {
    localStorage.removeItem("access_token");
    localStorage.removeItem("refresh_token");
  };
}

const randomUrlSafeValue = () => {
  const bytes = crypto.getRandomValues(new Uint8Array(32));
  return base64UrlEncode(String.fromCharCode(...bytes));
};
