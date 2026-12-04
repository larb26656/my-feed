import { Filter } from "lucide-react";
import {
	type CSSProperties,
	createContext,
	type ReactNode,
	useContext,
	useEffect,
	useRef,
	useState,
} from "react";
import { Button } from "#/components/ui/button";
import {
	Drawer,
	DrawerContent,
	DrawerTitle,
	DrawerTrigger,
} from "#/components/ui/drawer";
import {
	Popover,
	PopoverContent,
	PopoverTitle,
	PopoverTrigger,
} from "#/components/ui/popover";

const compactQuery = "(max-width: 767px)";

type FilterMode = "instant" | "apply";
type CloseReason = "open" | "dismiss" | "apply" | "instant";

export type FilterButtonProps = {
	mode?: FilterMode;
	active: boolean;
	label?: string;
	title?: string;
	onClear: () => void;
	onApply?: () => void;
	onCancel?: () => void;
	open?: boolean;
	onOpenChange?: (open: boolean) => void;
	children: ReactNode;
};

type FilterPanelContextValue = {
	close: () => void;
};

const FilterPanelContext = createContext<FilterPanelContextValue | null>(null);

export function useFilterPanel() {
	const panel = useContext(FilterPanelContext);
	if (!panel) {
		throw new Error("useFilterPanel must be used within FilterButton");
	}
	return panel;
}

function useCompactViewport() {
	const [compact, setCompact] = useState(() => {
		if (
			typeof window === "undefined" ||
			typeof window.matchMedia !== "function"
		) {
			return false;
		}
		return window.matchMedia(compactQuery).matches;
	});

	useEffect(() => {
		if (typeof window.matchMedia !== "function") return;
		const media = window.matchMedia(compactQuery);
		const update = () => setCompact(media.matches);
		update();
		media.addEventListener("change", update);
		return () => media.removeEventListener("change", update);
	}, []);

	return compact;
}

function useViewportHeight() {
	const [height, setHeight] = useState<number | null>(null);

	useEffect(() => {
		const viewport = window.visualViewport;
		if (!viewport) return;
		const update = () => setHeight(viewport.height);
		update();
		viewport.addEventListener("resize", update);
		viewport.addEventListener("scroll", update);
		return () => {
			viewport.removeEventListener("resize", update);
			viewport.removeEventListener("scroll", update);
		};
	}, []);

	return height;
}

function filterTrigger(label: string, active: boolean) {
	return (
		<Button
			type="button"
			variant="ghost"
			size="icon"
			aria-label={active ? `${label} (active)` : label}
		/>
	);
}

function FilterIcon({ active }: { active: boolean }) {
	return (
		<span className="relative">
			<Filter />
			{active ? (
				<span
					data-slot="filter-active-dot"
					aria-hidden="true"
					className="absolute -top-1 -right-1 size-2 rounded-full bg-red-500 ring-2 ring-background"
				/>
			) : null}
		</span>
	);
}

function FilterPanelFrame({
	title,
	active,
	mode,
	onClear,
	onApply,
	onDismiss,
	children,
}: {
	title: ReactNode;
	active: boolean;
	mode: FilterMode;
	onClear: () => void;
	onApply: () => void;
	onDismiss: () => void;
	children: ReactNode;
}) {
	return (
		<>
			<div className="flex shrink-0 items-center justify-between gap-3 px-4 pt-4 pb-2">
				{title}
				{active ? (
					<Button type="button" variant="ghost" size="sm" onClick={onClear}>
						Clear
					</Button>
				) : null}
			</div>
			<div className="flex min-h-0 flex-1 flex-col overflow-hidden px-3 pb-3">
				{children}
			</div>
			{mode === "apply" ? (
				<div className="mt-auto flex shrink-0 gap-2 border-t p-3">
					<Button
						type="button"
						variant="outline"
						className="flex-1"
						onClick={onDismiss}
					>
						Cancel
					</Button>
					<Button type="button" className="flex-1" onClick={onApply}>
						Apply
					</Button>
				</div>
			) : null}
		</>
	);
}

export function FilterButton({
	mode = "instant",
	active,
	label = "Filter",
	title = "Filter",
	onClear,
	onApply,
	onCancel,
	open: openProp,
	onOpenChange,
	children,
}: FilterButtonProps) {
	const compact = useCompactViewport();
	const viewportHeight = useViewportHeight();
	const [uncontrolledOpen, setUncontrolledOpen] = useState(false);
	const isControlled = openProp !== undefined;
	const open = isControlled ? openProp : uncontrolledOpen;
	const openRef = useRef(open);
	if (isControlled) openRef.current = open;
	const modeRef = useRef(mode);
	modeRef.current = mode;
	const onCancelRef = useRef(onCancel);
	onCancelRef.current = onCancel;
	const onApplyRef = useRef(onApply);
	onApplyRef.current = onApply;
	const onOpenChangeRef = useRef(onOpenChange);
	onOpenChangeRef.current = onOpenChange;

	function commitOpen(next: boolean, reason: CloseReason) {
		if (openRef.current === next) return;
		openRef.current = next;
		if (!next && reason === "dismiss" && modeRef.current === "apply") {
			onCancelRef.current?.();
		}
		if (!isControlled) setUncontrolledOpen(next);
		onOpenChangeRef.current?.(next);
		openRef.current = next;
	}

	const commitRef = useRef(commitOpen);
	commitRef.current = commitOpen;

	const panel = useRef<FilterPanelContextValue>({
		close: () => {
			if (modeRef.current === "apply") return;
			commitRef.current(false, "instant");
		},
	});

	function handleOpenChange(next: boolean) {
		commitOpen(next, next ? "open" : "dismiss");
	}

	function handleApply() {
		onApplyRef.current?.();
		commitOpen(false, "apply");
	}

	function handleDismiss() {
		commitOpen(false, "dismiss");
	}

	const frame = (
		<FilterPanelContext.Provider value={panel.current}>
			<FilterPanelFrame
				title={
					compact ? (
						<DrawerTitle>{title}</DrawerTitle>
					) : (
						<PopoverTitle>{title}</PopoverTitle>
					)
				}
				active={active}
				mode={mode}
				onClear={onClear}
				onApply={handleApply}
				onDismiss={handleDismiss}
			>
				{children}
			</FilterPanelFrame>
		</FilterPanelContext.Provider>
	);

	if (compact) {
		return (
			<Drawer
				open={open}
				onOpenChange={handleOpenChange}
				swipeDirection="down"
				showSwipeHandle
			>
				<DrawerTrigger render={filterTrigger(label, active)}>
					<FilterIcon active={active} />
				</DrawerTrigger>
				<DrawerContent
					className="overflow-hidden"
					style={
						viewportHeight
							? ({
									"--drawer-content-max-height": `min(32rem, ${Math.max(viewportHeight - 12, 220)}px)`,
								} as CSSProperties)
							: undefined
					}
				>
					{frame}
				</DrawerContent>
			</Drawer>
		);
	}

	return (
		<Popover open={open} onOpenChange={handleOpenChange}>
			<PopoverTrigger render={filterTrigger(label, active)}>
				<FilterIcon active={active} />
			</PopoverTrigger>
			<PopoverContent
				align="end"
				className="max-h-[min(32rem,var(--available-height))] w-80 gap-0 overflow-hidden p-0"
			>
				{frame}
			</PopoverContent>
		</Popover>
	);
}
