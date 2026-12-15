[**vkCmdDispatchIndirect**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchIndirect.html) — Dispatch compute work items with indirect parameters

To record an indirect dispatching command, call:

```c
// Provided by VK_VERSION_1_0
void vkCmdDispatchIndirect(
    VkCommandBuffer commandBuffer,
    VkBuffer buffer,
    VkDeviceSize offset);
```

## Parameters

- `commandBuffer` is the command buffer into which the command will be recorded.
- `buffer` is the buffer containing dispatch parameters.
- `offset` is the byte offset into `buffer` where parameters begin.

## Description

`vkCmdDispatchIndirect` behaves similarly to [vkCmdDispatch](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatch.html) except that the parameters are read by the device from a buffer during execution. The parameters of the dispatch are encoded in a [VkDispatchIndirectCommand](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchIndirectCommand.html) structure taken from `buffer` starting at `offset`.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchIndirect.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdDispatchIndirect is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html)
