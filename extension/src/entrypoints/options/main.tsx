import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "../../ui/styles.css";
import { App } from "./App";

const root = document.getElementById("root");
if (!root) throw new Error("Missing options root");

createRoot(root).render(
	<StrictMode>
		<App />
	</StrictMode>,
);
