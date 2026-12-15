[**vkCmdEndRenderPass**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRenderPass.html) — End the current render pass

To record a command to end a render pass instance after recording the commands for the last subpass, call:

> This functionality is superseded by [vkCmdEndRenderPass2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkCmdEndRenderPass2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-renderpass2) for more information.

```c
// Provided by VK_VERSION_1_0
void vkCmdEndRenderPass(
    VkCommandBuffer                             commandBuffer);
```

## Parameters

- `commandBuffer` is the command buffer in which to end the current render pass instance.

## Description

Ending a render pass instance performs any multisample resolve operations on the final subpass.

> There is no implicit ordering between separate render passes, even in the same command buffer, and even when the attachments match. Some applications rely on the continuation of [rasterization order](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-order) between multiple render passes with attachments defined in the same way, in order to perform non-rendering operations (such as copies or compute operations) between draw calls, but this has never been required by the Specification. There is also no explicit barrier currently in the API that provides the guarantee that applications rely on without additional performance penalties.
>
> New applications should avoid relying on this ordering until an appropriate barrier is added to the API.
>
> Implementations where applications are performing this splitting are encouraged to continue supporting this guarantee until a suitable barrier is added to the API.
>
> Existing applications relying on this ordering should expect that it will continue working on platforms where it currently does. Once a new extension adds support for a new barrier, developers are encouraged to adapt their applications to use this when available.

### Valid Usage

- The current subpass index **must** be equal to the number of subpasses in the render pass minus one
- This command **must** not be recorded when transform feedback is active
- The current render pass instance **must** not have been begun with [vkCmdBeginRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html)
- If `vkCmdBeginQuery`* was called within a subpass of the render pass, the corresponding `vkCmdEndQuery`* **must** have been called subsequently within the same subpass
- This command **must** not be recorded when [per-tile execution model](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-per-tile-execution-model) is enabled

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

vkCmdEndRenderPass is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
