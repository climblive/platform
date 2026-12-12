import "@awesome.me/webawesome/dist/components/icon/icon.js";
import WaToast from "@awesome.me/webawesome/dist/components/toast/toast.js";
import { isAxiosError } from "axios";

export const toastError = (error: unknown, message: string) => {
  let title = "An unexpected error occurred";

  if (isAxiosError(error)) {
    if (
      error.code === "ECONNABORTED" ||
      error.code === "ETIMEDOUT" ||
      error.response?.status === 408 ||
      error.response?.status === 504
    ) {
      title = "Request timed out";
      message +=
        " The connection may be slow or unstable. Check your internet connection and try again.";
    } else if (error.code === "ERR_NETWORK") {
      title = "Connection problem";
      message +=
        " Unable to reach the server. Check your internet connection and try again.";
    }
  }

  toast({
    title,
    message,
    icon: "circle-exclamation",
    variant: "danger",
    duration: 5000,
  });
};

type ToastOptions = {
  title: string;
  message: string;
  icon: string;
  variant?: "neutral" | "brand" | "success" | "danger" | "warning";
  duration?: number;
};

export const toast = (options: ToastOptions) => {
  const toast = document.querySelector("wa-toast");

  if (!toast || !(toast instanceof WaToast)) {
    return;
  }

  toast.create(
    `
        <wa-icon name="${options.icon}" slot="icon"></wa-icon>
        <strong>${options.title}</strong><br />
        ${options.message}
    `,
    {
      allowHtml: true,
      variant: options.variant ?? "neutral",
      duration: options.duration ?? 5000,
      size: "s",
    },
  );
};
