export interface SteamCache {
	devices: Device[];
	recent_games: Game[];
}

export interface Device {
	id: string;
	cpu: string;
	os: string;
	gpu: string;
	memory_gb: number;
	storage_gb: number;
}

export interface Game {
	name: string;
	app_id: number;
	url: string;
	icon_url: string;
	header_url: string;
	header_blur_hash: string;
	last_played_device_id: string;
}

export function libraryCoverURL(game: Game): string {
	return `https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/${game.app_id}/library_600x900.jpg`;
}
