import { useEffect, useState } from "react";
import { browser } from "wxt/browser";
import { originPermissionPattern } from "../../lib/permissions";
import {
	connectionSummary,
	loadExtensionConfig,
	requestTestConnection,
	saveExtensionConfig,
} from "../../lib/runtime-client";
import { validateBaseUrl } from "../../lib/url";
import { BrandMark } from "../../ui/BrandMark";
import { StatusBanner, type StatusTone } from "../../ui/StatusBanner";

type Status = { tone: StatusTone; message: string } | null;
type Pending = "test" | "save" | null;

export function App() {
	const [baseUrl, setBaseUrl] = useState("");
	const [apiKey, setApiKey] = useState("");
	const [showKey, setShowKey] = useState(false);
	const [ready, setReady] = useState(false);
	const [pending, setPending] = useState<Pending>(null);
	const [status, setStatus] = useState<Status>(null);

	useEffect(() => {
		let active = true;
		void loadExtensionConfig().then((config) => {
			if (!active) return;
			setBaseUrl(config.baseUrl);
			setApiKey(config.apiKey);
			setReady(true);
		});
		return () => {
			active = false;
		};
	}, []);

	function validatedFields():
		| { ok: true; baseUrl: string; apiKey: string; pattern: string }
		| { ok: false; message: string } {
		const validated = validateBaseUrl(baseUrl);
		if (!validated.ok) return validated;
		const key = apiKey.trim();
		if (!key) return { ok: false, message: "Enter an API key." };
		return {
			ok: true,
			baseUrl: validated.baseUrl,
			apiKey: key,
			pattern: originPermissionPattern(validated.baseUrl),
		};
	}

	async function requestOrigin(
		pattern: string,
	): Promise<"granted" | "denied" | "failed"> {
		// permissions.request must be the first await in the click handler.
		// An earlier contains() check consumes the user gesture and Chrome
		// then refuses to show the permission prompt.
		try {
			const granted = await browser.permissions.request({ origins: [pattern] });
			return granted ? "granted" : "denied";
		} catch (error) {
			setStatus({
				tone: "error",
				message:
					error instanceof Error
						? error.message
						: "Chrome did not grant access to this My Feed origin.",
			});
			return "failed";
		}
	}

	async function onTest() {
		const fields = validatedFields();
		if (!fields.ok) {
			setStatus({ tone: "error", message: fields.message });
			return;
		}
		const permission = await requestOrigin(fields.pattern);
		if (permission === "failed") return;
		if (permission === "denied") {
			setStatus({
				tone: "error",
				message: `Chrome did not allow access to ${new URL(fields.baseUrl).origin}. Allow it to test the connection.`,
			});
			return;
		}
		setPending("test");
		setStatus({ tone: "info", message: "Checking connection…" });
		const result = await requestTestConnection(fields);
		setPending(null);
		if (result.ok) {
			setStatus({ tone: "success", message: connectionSummary(result.count) });
			return;
		}
		setStatus({ tone: "error", message: result.message });
	}

	async function onSave() {
		const fields = validatedFields();
		if (!fields.ok) {
			setStatus({ tone: "error", message: fields.message });
			return;
		}
		const permission = await requestOrigin(fields.pattern);
		if (permission === "failed") return;
		setPending("save");
		try {
			await saveExtensionConfig(fields);
		} catch (error) {
			setPending(null);
			setStatus({
				tone: "error",
				message:
					error instanceof Error ? error.message : "Could not save settings.",
			});
			return;
		}
		setBaseUrl(fields.baseUrl);
		setApiKey(fields.apiKey);
		setPending(null);
		if (permission === "denied") {
			setStatus({
				tone: "error",
				message: `Configuration saved, but Chrome did not allow access to ${new URL(fields.baseUrl).origin}. Use Test connection and allow access.`,
			});
			return;
		}
		setStatus({ tone: "success", message: "Configuration saved." });
	}

	return (
		<main className="options-page">
			<form
				className="options-card"
				onSubmit={(event) => {
					event.preventDefault();
					void onSave();
				}}
			>
				<div className="options-heading">
					<BrandMark />
					<div>
						<h1>My Feed</h1>
						<p className="lede">Extension settings</p>
					</div>
				</div>

				<label className="field" htmlFor="base-url">
					<span className="field-label">My Feed base URL</span>
					<input
						id="base-url"
						type="url"
						inputMode="url"
						placeholder="http://localhost:8080"
						value={baseUrl}
						onChange={(event) => setBaseUrl(event.target.value)}
						autoComplete="off"
						spellCheck={false}
						required
					/>
					<span className="hint">
						http:// or https://, without a trailing slash. Chrome asks to access
						only this site.
					</span>
				</label>

				<div className="field">
					<label className="field-label" htmlFor="api-key">
						API key
					</label>
					<div className="secret-row">
						<input
							id="api-key"
							type={showKey ? "text" : "password"}
							value={apiKey}
							onChange={(event) => setApiKey(event.target.value)}
							autoComplete="off"
							spellCheck={false}
							required
						/>
						<button
							type="button"
							className="button compact"
							aria-pressed={showKey}
							onClick={() => setShowKey((current) => !current)}
						>
							{showKey ? "Hide" : "Show"}
						</button>
					</div>
					<span className="hint">
						The same value as MY_FEED_API_KEY. It stays in this browser’s
						extension storage.
					</span>
				</div>

				<div className="actions">
					<button
						type="button"
						className="button secondary"
						disabled={!ready || pending !== null}
						onClick={() => {
							void onTest();
						}}
					>
						{pending === "test" ? "Testing…" : "Test connection"}
					</button>
					<button
						type="submit"
						className="button"
						disabled={!ready || pending !== null}
					>
						{pending === "save" ? "Saving…" : "Save configuration"}
					</button>
				</div>

				{status ? (
					<StatusBanner tone={status.tone} message={status.message} />
				) : null}
			</form>
		</main>
	);
}
