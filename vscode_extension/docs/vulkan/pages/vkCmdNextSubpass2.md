[**vkCmdNextSubpass2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdNextSubpass2.html) — Transition to the next subpass of a render pass

To transition to the next subpass in the render pass instance after recording the commands for a subpass, call:

> This functionality is superseded by [Vulkan Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-dynamicrendering) for more information.

```c
// Provided by VK_VERSION_1_2
void vkCmdNextSubpass2(
    VkCommandBuffer                             commandBuffer,
    const VkSubpassBeginInfo*                   pSubpassBeginInfo,
    const VkSubpassEndInfo*                     pSubpassEndInfo);
```

```c
// Provided by VK_KHR_create_renderpass2
// Equivalent to vkCmdNextSubpass2
void vkCmdNextSubpass2KHR(
    VkCommandBuffer commandBuffer,
    const VkSubpassBeginInfo* pSubpassBeginInfo,
    const VkSubpassEndInfo* pSubpassEndInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pSubpassBeginInfo` is a pointer to a [VkSubpassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassBeginInfo.html) structure containing information about the subpass which is about to begin rendering.
- `pSubpassEndInfo` is a pointer to a [VkSubpassEndInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassEndInfo.html) structure containing information about how the previous subpass will be ended.

## Description

`vkCmdNextSubpass2` is semantically identical to [vkCmdNextSubpass](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdNextSubpass.html), except that it is extensible, and that `contents` is provided as part of an extensible structure instead of as a flat parameter.

### Valid Usage

- The current subpass index **must** be less than the number of subpasses in the render pass minus one
- This command **must** not be recorded when transform feedback is active

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action, State, Synchronization

### Conditional Rendering

vkCmdNextSubpass2 is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_create\_renderpass2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_create_renderpass2.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkSubpassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassBeginInfo.html), [VkSubpassEndInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassEndInfo.html)
