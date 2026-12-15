[**vkCmdBindIndexBuffer3KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer3KHR.html) — Bind an address range as an index buffer to a command buffer

To bind an address range as an index buffer to a command buffer, call:

```c
// Provided by VK_KHR_device_address_commands
void vkCmdBindIndexBuffer3KHR(
    VkCommandBuffer commandBuffer,
    const VkBindIndexBuffer3InfoKHR* pInfo);
```

## Parameters

- `commandBuffer` is the command buffer into which the command is recorded.
- `pInfo` is a pointer to a [VkBindIndexBuffer3InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindIndexBuffer3InfoKHR.html) structure defining parameters of this command.

## Description

The [bound index buffer range](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#index-buffer-range) is set to the range of memory indicated by `pInfo->addressRange`.

If the [`nullDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nullDescriptor) feature is enabled, `pInfo->addressRange.size` and `pInfo->addressRange.address` **can** be 0. When the size and address are 0, every index read from this binding will return a value of zero.

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Command Properties

- **Command Buffer Levels** Primary, Secondary
- **Render Pass Scope** Both
- **Video Coding Scope** Outside
- **Supported Queue Types** VK\_QUEUE\_GRAPHICS\_BIT
- **Command Type** State

### Conditional Rendering

vkCmdBindIndexBuffer3KHR is not affected by [conditional rendering](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#drawing-conditional-rendering)

## See Also

[VK\_KHR\_device\_address\_commands](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_device_address_commands.html), [VkBindIndexBuffer3InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindIndexBuffer3InfoKHR.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html)
