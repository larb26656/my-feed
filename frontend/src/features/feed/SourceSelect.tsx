import { SearchableSelect } from "#/components/SearchableSelect";
import { SourceAvatar } from "#/components/SourceAvatar";
import type { Source } from "./types";

export function SourceSelect({
	sources,
	value,
	onChange,
}: {
	sources: Source[];
	value?: string;
	onChange: (sourceId: string | undefined) => void;
}) {
	const selected = sources.some((source) => source.id === value)
		? value
		: undefined;
	return (
		<SearchableSelect
			label="Source"
			allLabel="All sources"
			emptyText="No source found"
			searchPlaceholder="Search sources"
			value={selected}
			onValueChange={onChange}
			options={sources.map((source) => ({
				value: source.id,
				label: source.name,
				icon: (
					<SourceAvatar
						name={source.name}
						imageId={source.profileImageId}
						sourceId={source.id}
						size={28}
					/>
				),
			}))}
		/>
	);
}
