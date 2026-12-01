import { Avatar, Style } from "@dicebear/core";
import definition from "@dicebear/styles/loops.json" with { type: "json" };
import { useMemo, useState } from "react";
import { mediaURL } from "#/lib/api/client";
import { cn } from "#/lib/utils";

const loops = new Style(definition);

export function SourceAvatar({
	name,
	imageId,
	size = 40,
	className,
}: {
	name: string;
	imageId?: string | null;
	sourceId?: string;
	size?: number;
	className?: string;
}) {
	const [failedImage, setFailedImage] = useState<string | null>(null);
	const seed = name.trim() || "Source";
	const url = imageId ? mediaURL(imageId) : undefined;
	const sourceImage = url !== failedImage ? url : undefined;
	const generatedImage = useMemo(
		() =>
			new Avatar(loops, {
				seed,
				size: size * 2,
				borderRadius: 50,
			}).toDataUri(),
		[seed, size],
	);

	return (
		<img
			src={sourceImage ?? generatedImage}
			alt={`${seed} avatar`}
			width={size}
			height={size}
			onError={sourceImage ? () => setFailedImage(sourceImage) : undefined}
			className={cn(
				"shrink-0 overflow-hidden rounded-full object-cover",
				className,
			)}
			style={{ width: size, height: size }}
		/>
	);
}
