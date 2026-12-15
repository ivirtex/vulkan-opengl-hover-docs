[**vkCmdBeginRenderPass**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass.html) — Begin a new render pass

To begin a render pass instance, call:

> This functionality is superseded by [vkCmdBeginRenderPass2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkCmdBeginRenderPass2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-renderpass2) for more information.

```c
// Provided by VK_VERSION_1_0
void vkCmdBeginRenderPass(
    VkCommandBuffer                             commandBuffer,
    const VkRenderPassBeginInfo*                pRenderPassBegin,
    VkSubpassContents                           contents);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pRenderPassBegin` is a pointer to a [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html) structure specifying the render pass to begin an instance of, and the framebuffer the instance uses.
- `contents` is a [VkSubpassContents](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html) value specifying how the commands in the first subpass will be provided.

## Description

After beginning a render pass instance, the command buffer is ready to record the commands for the first subpass of that render pass.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRenderPass.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action, State, Synchronization

### Conditional Rendering

vkCmdBeginRenderPass is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassBeginInfo.html), [VkSubpassContents](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassContents.html)
