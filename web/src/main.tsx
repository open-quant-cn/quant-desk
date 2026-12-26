import { QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { createRoot } from "react-dom/client";
import { queryClient, router } from "./router";
import "./styles.css";

const rootElement = document.getElementById("app");
if (!rootElement) {
	throw new Error("Root element not found");
}

createRoot(rootElement).render(
	<QueryClientProvider client={queryClient}>
		<RouterProvider router={router} />
	</QueryClientProvider>,
);
