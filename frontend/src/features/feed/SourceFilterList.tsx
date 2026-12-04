import { Check } from "lucide-react";
import { type ReactNode, useId } from "react";
import { SourceAvatar } from "#/components/SourceAvatar";
import { cn } from "#/lib/utils";
import type { Source } from "./types";

export function SourceFilterList({
	sources,
	value,
	onChange,
}: {
	sources: Source[];
	value?: string;
	onChange: (sourceId: string | undefined) => void;
}) {
	const group = useId();
	const selected = sources.some((source) => source.id === value)
		? value
		: undefined;
	return (
		<fieldset className="flex min-w-0 flex-col border-0 p-0">
			<legend className="sr-only">Sources</legend>
			<SourceFilterOption
				group={group}
				name="All sources"
				selected={selected === undefined}
				onSelect={() => onChange(undefined)}
			/>
			{sources.map((source) => (
				<SourceFilterOption
					key={source.id}
					group={group}
					name={source.name}
					selected={selected === source.id}
					onSelect={() => onChange(source.id)}
					avatar={
						<SourceAvatar
							name={source.name}
							imageId={source.profileImageId}
							sourceId={source.id}
							size={32}
						/>
					}
				/>
			))}
		</fieldset>
	);
}

function SourceFilterOption({
	group,
	name,
	selected,
	onSelect,
	avatar,
}: {
	group: string;
	name: string;
	selected: boolean;
	onSelect: () => void;
	avatar?: ReactNode;
}) {
	return (
		<label
			className={cn(
				"relative flex cursor-pointer items-center gap-3 rounded-lg px-2 py-2 text-sm hover:bg-muted has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring",
				selected && "bg-muted",
			)}
		>
			<input
				type="radio"
				name={group}
				className="sr-only"
				checked={selected}
				onChange={onSelect}
			/>
			{avatar ? (
				<span aria-hidden="true" className="pointer-events-none">
					{avatar}
				</span>
			) : null}
			<span className="pointer-events-none min-w-0 flex-1 truncate">
				{name}
			</span>
			<Check
				aria-hidden="true"
				className={cn(
					"pointer-events-none size-4 shrink-0",
					selected ? "opacity-100" : "opacity-0",
				)}
			/>
		</label>
	);
}
