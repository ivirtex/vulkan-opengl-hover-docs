import * as vscode from 'vscode';
import { readFile } from 'fs/promises';
import path from 'path';

export class HoverProvider implements vscode.HoverProvider {
    private indexes = new Map<string, Promise<Record<string, string>>>();

    constructor(private vulkanPages: Map<string, string>, private docsPath: string) { }

    // Load each index on demand and share the first read across concurrent hovers.
    private async lookup(index: string, word: string): Promise<string | undefined> {
        let pending = this.indexes.get(index);
        if (!pending) {
            pending = readFile(path.join(this.docsPath, index), 'utf8').then(data => JSON.parse(data));
            this.indexes.set(index, pending);
        }
        return (await pending)[word];
    }

    async provideHover(document: vscode.TextDocument, position: vscode.Position, token: vscode.CancellationToken): Promise<vscode.Hover | undefined> {
        const range = document.getWordRangeAtPosition(position);
        if (!range || token.isCancellationRequested) {
            return;
        }
        const word = document.getText(range);
        let markdown: string | undefined;
        if (/^gl[A-Z]/.test(word)) {
            markdown = await this.lookup('opengl/functions.json', word);
        } else if (word.startsWith('GL_')) {
            markdown = await this.lookup('opengl/constants.json', word);
        } else if (/^(?:vk|PFN_vk)/i.test(word)) {
            // Standalone pages such as VK_TRUE and VK_KHR_swapchain take precedence.
            const file = this.vulkanPages.get(word);
            if (file) {
                markdown = await readFile(file, 'utf8');
            } else if (word.startsWith('VK_')) {
                markdown = await this.lookup('vulkan/enum-values.json', word);
            }
        }
        if (markdown && !token.isCancellationRequested) {
            return new vscode.Hover(new vscode.MarkdownString(hoverPreview(markdown)), range);
        }
    }
}

// Keep huge enums such as VkStructureType intact on disk. The linked title
// opens the complete reference when the hover only shows the first part.
export function hoverPreview(markdown: string): string {
    const limit = 16000;
    if (markdown.length <= limit) {
        return markdown;
    }
    const preview = markdown.slice(0, markdown.lastIndexOf('\n', limit)).trimEnd();
    const inCode = (preview.match(/^```/gm)?.length ?? 0) % 2 !== 0;
    return preview + (inCode ? '\n```' : '') + '\n\n*Open the linked reference above to read the rest.*';
}
