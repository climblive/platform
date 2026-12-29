import { isAxiosError } from "axios";

export const registrationErrorMessage = (error: unknown) =>
  isAxiosError(error) && error.response?.data?.code === "competition_full"
    ? "This competition is full (500 registered competitors). Unused printed tickets do not reserve a place and have not been consumed. Ask an organizer for help."
    : "Registration failed. Check your details and try again. Your confirmation may have expired, this device’s account may have changed, or this account may already be registered.";
