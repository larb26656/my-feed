import {
	getSourceTypePresentation,
	sourceTypes,
} from "#/lib/source-type-presentation";

export function SourceTypeSelect({
	value,
	onChange,
}: {
	value?: string;
	onChange: (sourceType: string | undefined) => void;
}) {
	return (
		<label className="grid shrink-0 gap-1.5">
			<span className="text-xs font-medium text-muted-foreground">
				Source type
			</span>
			<select
				className="h-control w-full rounded-lg border border-input bg-transparent px-2.5 text-base outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 md:text-sm dark:bg-input/30"
				value={value ?? ""}
				onChange={(event) => onChange(event.target.value || undefined)}
			>
				<option value="">All types</option>
				{sourceTypes.map((type) => (
					<option key={type} value={type}>
						{getSourceTypePresentation(type).label}
					</option>
				))}
			</select>
		</label>
	);
}
