[**VkCommandBufferInheritanceViewportScissorInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceViewportScissorInfoNV.html) — Structure specifying command buffer inheritance information

The `VkCommandBufferInheritanceViewportScissorInfoNV` structure is defined as:

```c
// Provided by VK_NV_inherited_viewport_scissor
typedef struct VkCommandBufferInheritanceViewportScissorInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkBool32 viewportScissor2D;
    uint32_t viewportDepthCount;
    const VkViewport* pViewportDepths;
} VkCommandBufferInheritanceViewportScissorInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `viewportScissor2D` specifies whether the listed dynamic state is inherited.
- `viewportDepthCount` specifies the maximum number of viewports to inherit. When `viewportScissor2D` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), the behavior is as if this value is zero.
- `pViewportDepths` is a pointer to a [VkViewport](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewport.html) structure specifying the expected depth range for each inherited viewport.

## Description

If the `pNext` chain of [VkCommandBufferInheritanceInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferInheritanceInfo.html) includes a `VkCommandBufferInheritanceViewportScissorInfoNV` structure, then that structure controls whether a command buffer **can** inherit the following state from other command buffers:

- [VK\_DYNAMIC\_STATE\_SCISSOR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- [VK\_DYNAMIC\_STATE\_SCISSOR\_WITH\_COUNT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- [VK\_DYNAMIC\_STATE\_DISCARD\_RECTANGLE\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

as well as the following state, with restrictions on inherited depth values and viewport count:

- [VK\_DYNAMIC\_STATE\_VIEWPORT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- [VK\_DYNAMIC\_STATE\_VIEWPORT\_WITH\_COUNT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

If `viewportScissor2D` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), then the command buffer does not inherit the listed dynamic state, and **should** set this state itself. If this structure is not present, the behavior is as if `viewportScissor2D` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

If `viewportScissor2D` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then the listed dynamic state is inherited, and the command buffer **must** not set this state, except that the viewport and scissor count **may** be set by binding a graphics pipeline that does not specify this state as dynamic.

> Due to this restriction, applications **should** ensure either all or none of the graphics pipelines bound in this secondary command buffer use dynamic viewport/scissor counts.

When the command buffer is executed as part of the execution of a [vkCmdExecuteCommands](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteCommands.html) command, the inherited state (if enabled) is determined by the following procedure, performed separately for each dynamic state, and separately for each value for dynamic state that consists of multiple values (e.g. multiple viewports).

- With i being the index of the executed command buffer in the `pCommandBuffers` array of [vkCmdExecuteCommands](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteCommands.html), if i &gt; 0 and any secondary command buffer from index 0 to i-1 modifies the state, the inherited state is provisionally set to the final value set by the last such secondary command buffer. Binding a graphics pipeline defining the state statically is equivalent to setting the state to an undefined value.
- Otherwise, the tentatative inherited state is that of the primary command buffer at the point the [vkCmdExecuteCommands](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdExecuteCommands.html) command was recorded; if the state is undefined, then so is the provisional inherited state.
- If the provisional inherited state is an undefined value, then the state is not inherited.
- If the provisional inherited state is a viewport, with n being its viewport index, then if n ≥ `viewportDepthCount`, or if either [VkViewport](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewport.html)::`minDepth` or [VkViewport](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewport.html)::`maxDepth` are not equal to the respective values of the nth element of `pViewportDepths`, then the state is not inherited.
- If the provisional inherited state passes both checks, then it becomes the actual inherited state.

> There is no support for inheriting dynamic state from a secondary command buffer executed as part of a different `vkCmdExecuteCommands` command.

### Valid Usage

- If the [`inheritedViewportScissor2D`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-inheritedViewportScissor2D) feature is not enabled, `viewportScissor2D` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)
- If the [`multiViewport`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-multiViewport) feature is not enabled and `viewportScissor2D` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then `viewportDepthCount` **must** be `1`
- If `viewportScissor2D` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then `viewportDepthCount` **must** be greater than `0`
- If `viewportScissor2D` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then `pViewportDepths` **must** be a valid pointer to an array of `viewportDepthCount` valid `VkViewport` structures, except any requirements on `x`, `y`, `width`, and `height` do not apply
- If `viewportScissor2D` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), then the command buffer **must** be recorded with the [VK\_COMMAND\_BUFFER\_USAGE\_RENDER\_PASS\_CONTINUE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferUsageFlagBits.html)

## See Also

[VK\_NV\_inherited\_viewport\_scissor](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_inherited_viewport_scissor.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkViewport](https://docs.vulkan.org/refpages/latest/refpages/source/VkViewport.html)
