[**vkCmdDrawIndexedIndirect2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirect2KHR.html) — Draw primitives with indirect parameters through an address range and with indexed vertices

To record an indexed indirect drawing command, call:

```c
// Provided by VK_KHR_device_address_commands
void vkCmdDrawIndexedIndirect2KHR(
    VkCommandBuffer commandBuffer,
    const VkDrawIndirect2InfoKHR* pInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `pInfo` is a pointer to a [VkDrawIndirect2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirect2InfoKHR.html) structure defining parameters of this command.

## Description

`vkCmdDrawIndexedIndirect2KHR` behaves similarly to [vkCmdDrawIndexed](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexed.html) except that the parameters are read by the device from an address range during execution. `pInfo->drawCount` draws are executed by the command, with parameters taken from `pInfo->addressRange` starting at `addressRange.address` and increasing by `addressRange.stride` bytes for each successive draw. The parameters of each draw are encoded in an array of [VkDrawIndexedIndirectCommand](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndexedIndirectCommand.html) structures.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirect2KHR.html#_description)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Inside
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** Action

### Conditional Rendering

vkCmdDrawIndexedIndirect2KHR is affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkDrawIndirect2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDrawIndirect2InfoKHR.html)
