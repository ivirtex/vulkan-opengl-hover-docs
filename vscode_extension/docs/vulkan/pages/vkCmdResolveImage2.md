[**vkCmdResolveImage2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage2.html) — Resolve regions of an image

To resolve a multisample image to a non-multisample image, call:

```c
// Provided by VK_VERSION_1_3
void vkCmdResolveImage2(
    VkCommandBuffer commandBuffer,
    const VkResolveImageInfo2* pResolveImageInfo);
```

```c
// Provided by VK_KHR_copy_commands2
// Equivalent to vkCmdResolveImage2
void vkCmdResolveImage2KHR(
    VkCommandBuffer commandBuffer,
    const VkResolveImageInfo2* pResolveImageInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `pResolveImageInfo` is a pointer to a [VkResolveImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageInfo2.html) structure describing the resolve parameters.

## Description

This command is functionally identical to [vkCmdResolveImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage.html), but includes extensible sub-structures that include `sType` and `pNext` parameters, allowing them to be more easily extended.

### Valid Usage

- If `commandBuffer` is an unprotected command buffer and [`protectedNoFault`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-protectedNoFault) is not supported, `srcImage` **must** not be a protected image
- If `commandBuffer` is an unprotected command buffer and [`protectedNoFault`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-protectedNoFault) is not supported, `dstImage` **must** not be a protected image
- If `commandBuffer` is a protected command buffer and [`protectedNoFault`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-protectedNoFault) is not supported, `dstImage` **must** not be an unprotected image

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdResolveImage2 is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkResolveImageInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageInfo2.html)
