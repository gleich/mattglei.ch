export interface Game {
	name: string;
	app_id: number;
	url: string;
	icon_url: string;
	header_url: string;
	header_blur_hash: string;
}

export function libraryCoverURL(game: Game): string {
	return `https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/${game.app_id}/library_600x900.jpg`;
}
