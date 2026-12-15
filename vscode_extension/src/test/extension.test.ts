import * as vscode from 'vscode';
import * as assert from 'assert';
import { createVulkanPageMap } from '../extension';
import { hoverPreview } from '../hover_provider';

import path from 'path';

suite('Vulkan & OpenGL Hover Docs Test Suite', () => {
	test('Vulkan aliases and pages resolve inside the pages directory', () => {
		const dir = path.resolve(__dirname, '../../src/test/test_files');
		const expected = new Map<string, string>();
		for (const name of ['PFN_vkDebugUtilsMessengerCallbackEXT', 'VK_SUBPASS_EXTERNAL', 'VkAccelerationStructureInstanceKHR', 'VkBufferCopy']) {
			expected.set(name, path.join(dir, 'pages', name + '.md'));
		}
		expected.set('VkTestAlias', path.join(dir, 'pages', 'VkBufferCopy.md'));
		assert.deepStrictEqual(createVulkanPageMap(dir), expected);
	});

	test('bundled aliases resolve to the original page and metadata is excluded', () => {
		const pages = createVulkanPageMap(path.resolve(__dirname, '../../docs/vulkan'));
		assert.ok(pages.has('VkBufferCopy2'));
		assert.strictEqual(pages.get('VkBufferCopy2KHR'), pages.get('VkBufferCopy2'));
		assert.ok(!pages.has('.last_update') && !pages.has('aliases.json') && !pages.has('enum-values.json'));
	});

	test('long declarations are shortened with a closing code fence', () => {
		const preview = hoverPreview('Header\n\n```c\n' + '    VK_EXAMPLE,\n'.repeat(2000) + '```');
		assert.ok(preview.length < 17000);
		assert.ok(preview.includes('VK_EXAMPLE,\n```\n\n'));
	});

	test('VS Code returns offline Markdown for C and C++ Vulkan symbols', async function () {
		this.timeout(20000);
		await vscode.extensions.getExtension('ivirtex.vulkan-hover-docs')!.activate();
		for (const [language, word, target] of [
			['c', 'vkCreateInstance', 'vkCreateInstance'],
			['cpp', 'VkBufferCopy2KHR', 'VkBufferCopy2'],
			['cpp', 'PFN_vkDebugUtilsMessengerCallbackEXT', 'PFN_vkDebugUtilsMessengerCallbackEXT'],
			['c', 'VK_SUBPASS_EXTERNAL', 'VK_SUBPASS_EXTERNAL'],
		]) {
			const doc = await vscode.workspace.openTextDocument({ language, content: word });
			const hovers = await vscode.commands.executeCommand<vscode.Hover[]>(
				'vscode.executeHoverProvider', doc.uri, new vscode.Position(0, 2));
			const contents = hovers.flatMap(hover => hover.contents);
			assert.ok(contents.some(item => typeof item !== 'string'
				&& item.value.includes('https://docs.vulkan.org/refpages/latest/refpages/source/' + target + '.html')
				&& item.value.includes('```c\n')), word);
		}
	});

	test('OpenGL hovers resolve core variants, legacy functions, constants and flag bits', async function () {
		this.timeout(20000);
		await vscode.extensions.getExtension('ivirtex.vulkan-hover-docs')!.activate();
		for (const [language, word, ...expected] of [
			['c', 'glBindBuffer', 'OpenGL 1.5', 'void glBindBuffer(GLenum target, GLuint buffer);', 'GL_INVALID_ENUM'],
			['cpp', 'glUniform4fv', 'glUniform.xhtml', 'glUniform4fv(GLint location, GLsizei count, const GLfloat *value);'],
			['c', 'glUniform4dv', 'OpenGL 4.0', 'glUniform.xhtml', 'const GLdouble *value'],
			['cpp', 'glSpecializeShader', 'OpenGL 4.6', 'SPIR-V'],
			['cpp', 'GL_ARRAY_BUFFER', 'GL_ARRAY_BUFFER = 0x8892', 'glBindBuffer.xhtml'],
			['c', 'GL_COLOR_BUFFER_BIT', 'GL_COLOR_BUFFER_BIT = 0x00004000', 'glClear.xhtml'],
			['c', 'GL_TIMEOUT_IGNORED', '0xFFFFFFFFFFFFFFFF'],
			['cpp', 'glBegin', 'OpenGL 1.0', 'Legacy (compatibility profile)', 'glBegin.xml', 'GL_TRIANGLES', 'GL_INVALID_ENUM'],
			['c', 'glEnd', 'glBegin.xml', 'void glEnd(void);', 'Legacy'],
			['cpp', 'glVertex3f', 'glVertex.xml', 'void glVertex3f(GLfloat x, GLfloat y, GLfloat z);', 'Legacy'],
			['c', 'glVertexP2ui', 'compatibility.pdf', 'OpenGL 3.3', 'Legacy'],
			['c', 'glUniform'], ['c', 'GL_NOT_A_TOKEN'], ['cpp', 'gl_Position'], ['cpp', 'glBlendBarrier'],
		]) {
			const doc = await vscode.workspace.openTextDocument({ language, content: word });
			const hovers = await vscode.commands.executeCommand<vscode.Hover[]>(
				'vscode.executeHoverProvider', doc.uri, new vscode.Position(0, 2));
			const matches = hovers.flatMap(hover => hover.contents).filter(item =>
				typeof item !== 'string' && item.value.includes('https://registry.khronos.org/OpenGL')
				&& expected.every(part => item.value.includes(part)));
			assert.strictEqual(matches.length, expected.length ? 1 : 0, word);
		}
	});

	test('enum and flag hovers show only the selected value and its own availability', async function () {
		this.timeout(20000);
		await vscode.extensions.getExtension('ivirtex.vulkan-hover-docs')!.activate();
		for (const [language, word, value, type, provider, detail] of [
			['c', 'VK_ERROR_DEVICE_LOST', '-4', 'VkResult', 'Vulkan 1.0', 'device has been lost'],
			['cpp', 'VK_BUFFER_USAGE_VERTEX_BUFFER_BIT', '0x00000080', 'VkBufferUsageFlagBits', 'Vulkan 1.0', 'vkCmdBindVertexBuffers'],
			['cpp', 'VK_PIPELINE_STAGE_2_COPY_BIT_KHR', '0x100000000ULL', 'VkPipelineStageFlagBits2', 'VK_KHR_synchronization2', 'Alias of `VK_PIPELINE_STAGE_2_COPY_BIT`'],
			['c', 'VK_STRUCTURE_TYPE_BUFFER_CREATE_INFO', '12', 'VkStructureType', 'Vulkan 1.0', 'VkBufferCreateInfo.html'],
		]) {
			const doc = await vscode.workspace.openTextDocument({ language, content: 'value = ' + word + ';' });
			const hovers = await vscode.commands.executeCommand<vscode.Hover[]>(
				'vscode.executeHoverProvider', doc.uri, new vscode.Position(0, 10));
			const expected = [word + ' = ' + value, type + '.html', provider, detail];
			assert.ok(hovers.flatMap(hover => hover.contents).some(item => typeof item !== 'string'
				&& expected.every(part => item.value.includes(part))
				&& !item.value.includes('typedef enum')), word);
		}
	});
});
