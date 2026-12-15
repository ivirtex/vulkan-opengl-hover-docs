[**vkCmdDispatchIndirect2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchIndirect2KHR.html) — Dispatch compute work items with indirect parameters through an address range

To record an indirect dispatching command, call:

```c
// Provided by VK_KHR_device_address_commands
void vkCmdDispatchIndirect2KHR(
    VkCommandBuffer commandBuffer,
    const VkDispatchIndirect2InfoKHR* pInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `pInfo` is a pointer to a [VkDispatchIndirect2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchIndirect2InfoKHR.html) structure defining parameters of this command.

## Description

`vkCmdDispatchIndirect2KHR` behaves similarly to [vkCmdDispatchIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchIndirect.html) except that the parameters, encoded in a [VkDispatchIndirectCommand](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchIndirectCommand.html) structure, are read by the device from an address range during execution.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchIndirect2KHR.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Outside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_COMPUTE\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdDispatchIndirect2KHR is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDispatchIndirect2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchIndirect2InfoKHR.html)
