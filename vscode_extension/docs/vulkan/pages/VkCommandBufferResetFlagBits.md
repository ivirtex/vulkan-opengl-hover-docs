[**VkCommandBufferResetFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferResetFlagBits.html) — Bitmask controlling behavior of a command buffer reset

Bits which **can** be set in [vkResetCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetCommandBuffer.html)::`flags`, controlling the reset operation, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkCommandBufferResetFlagBits {
    VK_COMMAND_BUFFER_RESET_RELEASE_RESOURCES_BIT = 0x00000001,
} VkCommandBufferResetFlagBits;
```

## Description

- [VK\_COMMAND\_BUFFER\_RESET\_RELEASE\_RESOURCES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferResetFlagBits.html) specifies that most or all memory resources currently owned by the command buffer **should** be returned to the parent command pool. If this flag is not set, then the command buffer **may** hold onto memory resources and reuse them when recording commands. `commandBuffer` is moved to the [initial state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle).

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBufferResetFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferResetFlags.html)
