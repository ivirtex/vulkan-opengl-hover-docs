import * as vscode from 'vscode';

import * as fs from 'fs';
import path from 'path';

import { HoverProvider } from './hover_provider';

export function activate(context: vscode.ExtensionContext) {
	const docs = path.join(context.extensionPath, 'docs');
	const vulkanPages = createVulkanPageMap(path.join(docs, 'vulkan'));
	const provider = new HoverProvider(vulkanPages, docs);
	const hoverProvider = vscode.languages.registerHoverProvider(['cpp', 'c'], provider);

	context.subscriptions.push(hoverProvider);

	console.log('[Vulkan & OpenGL Hover Docs] Extension activated.');
}

export function createVulkanPageMap(vulkanDir: string): Map<string, string> {
	const pagesDir = path.join(vulkanDir, 'pages');
	const pages = new Map<string, string>();
	for (const file of fs.readdirSync(pagesDir)) {
		if (file.endsWith('.md')) {
			pages.set(file.slice(0, -3), path.join(pagesDir, file));
		}
	}

	const aliases: Record<string, string> = JSON.parse(fs.readFileSync(path.join(vulkanDir, 'aliases.json'), 'utf8'));
	for (const [alias, name] of Object.entries(aliases)) {
		const target = pages.get(name);
		if (target) {
			pages.set(alias, target);
		}
	}
	return pages;
}

export function deactivate() { }
