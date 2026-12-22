export type StatusTone = "success" | "error" | "info";

export function StatusBanner({
	tone,
	message,
}: {
	tone: StatusTone;
	message: string;
}) {
	return (
		<output className="status" data-tone={tone}>
			{message}
		</output>
	);
}
