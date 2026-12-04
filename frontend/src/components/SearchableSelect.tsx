import { Check, ChevronsUpDown } from "lucide-react";
import { type ReactNode, useId, useState } from "react";
import { Button } from "#/components/ui/button";
import {
	Command,
	CommandEmpty,
	CommandGroup,
	CommandInput,
	CommandItem,
	CommandList,
} from "#/components/ui/command";
import { cn } from "#/lib/utils";

export type SearchableSelectOption = {
	value: string;
	label: string;
	/** Extra strings the search box matches in addition to the label. */
	keywords?: string[];
	/** Short secondary text shown on the row. The search box does not match it. */
	detail?: string;
	icon?: ReactNode;
};

const allValue = "__all__";

export function SearchableSelect({
	value,
	onValueChange,
	options,
	allLabel,
	emptyText = "No results found.",
	searchPlaceholder = "Search",
	label = "Select",
}: {
	value?: string;
	onValueChange: (value: string | undefined) => void;
	options: SearchableSelectOption[];
	allLabel?: string;
	emptyText?: string;
	searchPlaceholder?: string;
	label?: string;
}) {
	const [open, setOpen] = useState(false);
	const listId = useId();
	const selected = options.find((option) => option.value === value);

	function choose(next: string | undefined) {
		onValueChange(next);
		setOpen(false);
	}

	return (
		// The menu stays in the surrounding panel. A second portaled popup is
		// clipped by the bottom sheet and covered by the phone keyboard.
		<div className="flex min-h-0 flex-col gap-2">
			<Button
				type="button"
				variant="outline"
				role="combobox"
				aria-expanded={open}
				aria-controls={listId}
				aria-label={label}
				className="w-full justify-start gap-2 px-2.5 font-normal"
				onClick={() => setOpen((current) => !current)}
			>
				{selected?.icon ? (
					<span aria-hidden="true" className="shrink-0">
						{selected.icon}
					</span>
				) : null}
				<span className="truncate">{selected?.label ?? allLabel ?? label}</span>
				<ChevronsUpDown className="ml-auto size-4 opacity-50" />
			</Button>
			{open ? (
				<Command
					label={searchPlaceholder}
					className="min-h-0 overflow-hidden rounded-lg border bg-transparent"
					shouldFilter
					filter={(_value, search, keywords = []) => {
						const needle = search.trim().toLowerCase();
						if (!needle) return 1;
						return keywords.some((keyword) =>
							keyword.toLowerCase().includes(needle),
						)
							? 1
							: 0;
					}}
				>
					<CommandInput placeholder={searchPlaceholder} autoFocus />
					<CommandList id={listId} className="max-h-[min(16rem,40dvh)]">
						<CommandEmpty>{emptyText}</CommandEmpty>
						<CommandGroup>
							{allLabel ? (
								<CommandItem
									value={allValue}
									keywords={[allLabel]}
									onSelect={() => choose(undefined)}
								>
									<span className="truncate">{allLabel}</span>
									<Check
										aria-hidden="true"
										className={cn(
											"ml-auto size-4",
											selected ? "opacity-0" : "opacity-100",
										)}
									/>
								</CommandItem>
							) : null}
							{options.map((option) => (
								<CommandItem
									key={option.value}
									value={option.value}
									keywords={[option.label, ...(option.keywords ?? [])]}
									onSelect={() => choose(option.value)}
								>
									{option.icon ? (
										<span aria-hidden="true" className="shrink-0">
											{option.icon}
										</span>
									) : null}
									<span className="min-w-0 flex-1 truncate">
										{option.label}
									</span>
									{option.detail ? (
										<span
											aria-hidden="true"
											className="shrink-0 text-xs text-muted-foreground"
										>
											{option.detail}
										</span>
									) : null}
									<Check
										aria-hidden="true"
										className={cn(
											"ml-auto size-4",
											option.value === selected?.value
												? "opacity-100"
												: "opacity-0",
										)}
									/>
								</CommandItem>
							))}
						</CommandGroup>
					</CommandList>
				</Command>
			) : null}
		</div>
	);
}
