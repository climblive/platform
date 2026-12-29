import {
  currentIdentityQueryOptions,
  sessionActions,
  resolveCurrentIdentity,
  myScorecardsQueryOptions,
} from "@climblive/lib/queries";
import type { Identity } from "@climblive/lib/models";
import type { QueryClient } from "@tanstack/svelte-query";
import { isAxiosError } from "axios";

const checkSessionInterval = 60 * 1_000;

export class Authenticator {
  private authenticated = $state(false);
  private timer: ReturnType<typeof setInterval> | undefined;
  private generation = 0;
  private actions;
  public identity = $state<Identity>();
  public errorMessage = $state<string>();

  constructor(private queryClient: QueryClient) {
    this.actions = sessionActions(queryClient);
    localStorage.removeItem("access_token");
    localStorage.removeItem("refresh_token");
  }

  public isAuthenticated = () => this.authenticated;

  public authenticate = async () => {
    try {
      await this.refreshIdentity();
      this.startKeepAlive();
    } catch {
      this.errorMessage =
        "Your session could not be checked. Please try again.";
    }
  };

  public requestCode = (email: string) => this.actions.requestCode(email);

  public verifyCode = async (input: {
    email: string;
    id: string;
    code: string;
  }) => {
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
        return false;
      }
    }
    await this.actions.verifyCode(input);
    this.generation++;
    this.queryClient.clear();
    localStorage.removeItem("organizerId");
    await this.refreshIdentity();
    this.startKeepAlive();
    return true;
  };

  private refreshIdentity = async () => {
    const generation = this.generation;
    try {
      const identity = await this.queryClient.fetchQuery(
        currentIdentityQueryOptions(),
      );
      if (generation === this.generation) {
        this.identity = identity;
        this.authenticated = !!identity.email;
      }
    } catch (error) {
      if (
        isAxiosError(error) &&
        [401, 403].includes(error.response?.status ?? 0)
      ) {
        if (generation === this.generation) {
          this.identity = undefined;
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

  public logout = async () => {
    await this.actions.logout();
    this.generation++;
    this.stopKeepAlive();
    this.authenticated = false;
    this.identity = undefined;
    this.queryClient.clear();
    localStorage.removeItem("organizerId");
    window.location.assign("/admin");
  };
}
