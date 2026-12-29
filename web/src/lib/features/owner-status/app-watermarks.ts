import alacritty from '@iconify/icons-simple-icons/alacritty';
import applemusic from '@iconify/icons-simple-icons/applemusic';
import arc from '@iconify/icons-simple-icons/arc';
import bilibili from '@iconify/icons-simple-icons/bilibili';
import brave from '@iconify/icons-simple-icons/brave';
import clion from '@iconify/icons-simple-icons/clion';
import discord from '@iconify/icons-simple-icons/discord';
import docker from '@iconify/icons-simple-icons/docker';
import figma from '@iconify/icons-simple-icons/figma';
import firefox from '@iconify/icons-simple-icons/firefox';
import github from '@iconify/icons-simple-icons/github';
import gnometerminal from '@iconify/icons-simple-icons/gnometerminal';
import goland from '@iconify/icons-simple-icons/goland';
import googlechrome from '@iconify/icons-simple-icons/googlechrome';
import intellijidea from '@iconify/icons-simple-icons/intellijidea';
import iterm2 from '@iconify/icons-simple-icons/iterm2';
import jetbrains from '@iconify/icons-simple-icons/jetbrains';
import microsoftedge from '@iconify/icons-simple-icons/microsoftedge';
import neovim from '@iconify/icons-simple-icons/neovim';
import notion from '@iconify/icons-simple-icons/notion';
import obsidian from '@iconify/icons-simple-icons/obsidian';
import pycharm from '@iconify/icons-simple-icons/pycharm';
import safari from '@iconify/icons-simple-icons/safari';
import spotify from '@iconify/icons-simple-icons/spotify';
import steam from '@iconify/icons-simple-icons/steam';
import telegram from '@iconify/icons-simple-icons/telegram';
import vim from '@iconify/icons-simple-icons/vim';
import visualstudiocode from '@iconify/icons-simple-icons/visualstudiocode';
import webstorm from '@iconify/icons-simple-icons/webstorm';
import wechat from '@iconify/icons-simple-icons/wechat';

type IconifyData = {
	body: string;
	width?: number;
	height?: number;
};

type IconifyModule = IconifyData | { default?: IconifyData };

export type AppWatermarkGlyph = {
	viewBox: string;
	paths: string[];
	mode: 'fill' | 'stroke';
};

function extractGlyph(mod: IconifyModule): AppWatermarkGlyph {
	const raw =
		'body' in mod && typeof mod.body === 'string'
			? mod
			: 'default' in mod && mod.default && typeof mod.default.body === 'string'
				? mod.default
				: null;

	if (!raw) {
		return FALLBACK_APP;
	}

	const w = raw.width ?? 24;
	const h = raw.height ?? 24;
	const paths: string[] = [];
	const re = /\bd="([^"]+)"/g;
	let m: RegExpExecArray | null;
	while ((m = re.exec(raw.body)) !== null) {
		if (m[1]) paths.push(m[1]);
	}

	return paths.length > 0 ? { viewBox: `0 0 ${w} ${h}`, paths, mode: 'fill' } : FALLBACK_APP;
}

const FALLBACK_APP: AppWatermarkGlyph = {
	viewBox: '0 0 24 24',
	mode: 'stroke',
	paths: ['M3 5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5Z', 'M3 9h18']
};

const FALLBACK_BROWSER: AppWatermarkGlyph = {
	viewBox: '0 0 24 24',
	mode: 'stroke',
	paths: [
		'M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20Z',
		'M2 12h20',
		'M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20'
	]
};

const FALLBACK_CODE: AppWatermarkGlyph = {
	viewBox: '0 0 24 24',
	mode: 'stroke',
	paths: ['m8 7-5 5 5 5', 'm16 7 5 5-5 5', 'm14 4-4 16']
};

const FALLBACK_TERMINAL: AppWatermarkGlyph = {
	viewBox: '0 0 24 24',
	mode: 'stroke',
	paths: ['m5 7 5 5-5 5', 'M12 17h7']
};

const FALLBACK_MUSIC: AppWatermarkGlyph = {
	viewBox: '0 0 24 24',
	mode: 'stroke',
	paths: ['M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20Z', 'M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6Z']
};

// Phosphor Icons `fish-simple-fill`（已安装在 @iconify-json/ph），呼应「现实世界摸鱼」
const FALLBACK_OFFLINE: AppWatermarkGlyph = {
	viewBox: '0 0 256 256',
	mode: 'fill',
	paths: [
		'M168 76a12 12 0 1 1-12-12a12 12 0 0 1 12 12m42 79.08c-15.08 20.84-37.53 34.88-66.7 41.74c-20.08 4.72-43.54 6-70.12 3.93q2.4 17.82 6.72 37.54a8 8 0 0 1-6.1 9.52a7.8 7.8 0 0 1-1.72.19a8 8 0 0 1-7.81-6.29q-4.89-22.36-7.41-42.62q-20.22-2.51-42.58-7.41a8 8 0 0 1 3.43-15.63q19.7 4.32 37.5 6.73c-2.09-26.56-.78-50 3.93-70.06C66 83.55 80.05 61.1 100.88 46c14.12-10.24 39.26-22.36 78.39-22c21.19.21 40.83 4.33 43.81 6.08a8 8 0 0 1 2.83 2.83c1.75 3 5.87 22.59 6.08 43.78c.22 21.62-3.42 52.75-21.99 78.39m2.43-111.52a175.8 175.8 0 0 0-39.22-3.51c-24.34.64-44.71 6.49-60.76 17.39a96 96 0 0 0 86.09 86.1c10.91-16 16.76-36.42 17.4-60.76a175.8 175.8 0 0 0-3.5-39.22Z'
	]
};

const BRAND_RULES: Array<[RegExp, IconifyModule]> = [
	[/neovim|\bnvim\b/i, neovim],
	[/\bvim\b|gvim/i, vim],
	[/vs\s*code|visual\s*studio\s*code|\bcode\b/i, visualstudiocode],
	[/goland/i, goland],
	[/webstorm/i, webstorm],
	[/intellij|\bidea\b/i, intellijidea],
	[/pycharm/i, pycharm],
	[/clion/i, clion],
	[/jetbrains|datagrip|rider|rustrover|phpstorm/i, jetbrains],
	[/chrome|chromium/i, googlechrome],
	[/firefox|zen\s*browser|floorp/i, firefox],
	[/\barc\b/i, arc],
	[/brave/i, brave],
	[/safari/i, safari],
	[/\bedge\b/i, microsoftedge],
	[/spotify/i, spotify],
	[/apple\s*music/i, applemusic],
	[/bilibili/i, bilibili],
	[/alacritty/i, alacritty],
	[/iterm/i, iterm2],
	[/terminal|konsole|ghostty|wezterm|kitty|warp|foot/i, gnometerminal],
	[/steam/i, steam],
	[/telegram/i, telegram],
	[/discord/i, discord],
	[/wechat|微信/i, wechat],
	[/obsidian/i, obsidian],
	[/notion/i, notion],
	[/figma/i, figma],
	[/docker/i, docker],
	[/github/i, github]
];

const cache = new Map<string, AppWatermarkGlyph>();

export function resolveAppWatermark(process = '', category = ''): AppWatermarkGlyph {
	const key = `${process.trim().toLowerCase()}|${category.trim().toLowerCase()}`;
	const hit = cache.get(key);
	if (hit) return hit;

	let glyph: AppWatermarkGlyph | null = null;
	for (const [pattern, mod] of BRAND_RULES) {
		if (pattern.test(process)) {
			glyph = extractGlyph(mod);
			break;
		}
	}

	if (!glyph) {
		const cat = category.trim().toLowerCase();
		if (cat === 'offline') glyph = FALLBACK_OFFLINE;
		else if (cat === 'browser') glyph = FALLBACK_BROWSER;
		else if (cat === 'code' || cat === 'ide' || cat === 'editor') glyph = FALLBACK_CODE;
		else if (cat === 'terminal' || cat === 'shell') glyph = FALLBACK_TERMINAL;
		else if (cat === 'music' || cat === 'media') glyph = FALLBACK_MUSIC;
		else glyph = FALLBACK_APP;
	}

	cache.set(key, glyph);
	return glyph;
}
