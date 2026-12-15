[**vkCmdEndRendering2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRendering2KHR.html) — End a dynamic render pass instance

To end a render pass instance, call:

```c
// Provided by VK_KHR_maintenance10
void vkCmdEndRendering2KHR(
    VkCommandBuffer commandBuffer,
    const VkRenderingEndInfoKHR* pRenderingEndInfo);
```

```c
// Provided by VK_EXT_fragment_density_map_offset
// Equivalent to vkCmdEndRendering2KHR
void vkCmdEndRendering2EXT(
    VkCommandBuffer commandBuffer,
    const VkRenderingEndInfoKHR* pRenderingEndInfo);
```

## Parameters

- `commandBuffer` is the command buffer in which to record the command.
- `pRenderingEndInfo` is `NULL` or a pointer to a [VkRenderingEndInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingEndInfoKHR.html) structure containing information about how the render pass will be ended.

## Description

If the value of `pRenderingInfo->flags` used to begin this render pass instance included [VK\_RENDERING\_SUSPENDING\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html), then this render pass is suspended and will be resumed later in [submission order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-submission-order).

> There is no implicit ordering between separate render passes, even in the same command buffer, and even when the attachments match. Some applications rely on the continuation of [rasterization order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-order) between multiple render passes with attachments defined in the same way, in order to perform non-rendering operations (such as copies or compute operations) between draw calls, but this has never been required by the Specification. There is also no explicit barrier currently in the API that provides the guarantee that applications rely on without additional performance penalties.
>
> New applications should avoid relying on this ordering until an appropriate barrier is added to the API.
>
> Implementations where applications are performing this splitting are encouraged to continue supporting this guarantee until a suitable barrier is added to the API.
>
> Existing applications relying on this ordering should expect that it will continue working on platforms where it currently does. Once a new extension adds support for a new barrier, developers are encouraged to adapt their applications to use this when available.

### Valid Usage

- The current render pass instance **must** have been begun with [vkCmdBeginRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html)
- The current render pass instance **must** have been begun in `commandBuffer`
- This command **must** not be recorded when transform feedback is active
- If `vkCmdBeginQuery`* was called within the render pass, the corresponding `vkCmdEndQuery`* **must** have been called subsequently within the same subpass

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action, State

### Conditional Rendering

vkCmdEndRendering2KHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_EXT\_fragment\_density\_map\_offset](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map_offset.html), [VK\_KHR\_maintenance10](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance10.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkRenderingEndInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingEndInfoKHR.html)
