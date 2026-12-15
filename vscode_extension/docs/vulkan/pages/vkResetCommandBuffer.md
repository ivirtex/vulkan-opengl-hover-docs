[**vkResetCommandBuffer**](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetCommandBuffer.html) — Reset a command buffer to the initial state

To reset a command buffer, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkResetCommandBuffer(
    VkCommandBuffer commandBuffer,
    VkCommandBufferResetFlags flags);
```

## Parameters

- `commandBuffer` is the command buffer to reset. The command buffer **can** be in any state other than [pending](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle), and is moved into the [initial state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle).
- `flags` is a bitmask of [VkCommandBufferResetFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferResetFlagBits.html) controlling the reset operation.

## Description

Any primary command buffer that is in the [recording or executable state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle) and has `commandBuffer` recorded into it, becomes [invalid](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle).

After a command buffer is reset, any objects or memory specified by commands recorded into the command buffer **must** no longer be accessed when the command buffer is accessed by the implementation.

### Valid Usage

- `commandBuffer` **must** not be in the [pending state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle)
- `commandBuffer` **must** have been allocated from a pool that was created with the [VK\_COMMAND\_POOL\_CREATE\_RESET\_COMMAND\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateFlagBits.html)

### Host Synchronization

- Host access to `commandBuffer` **must** be externally synchronized
- Host access to the `VkCommandPool` that `commandBuffer` was allocated from **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html), [VkCommandBufferResetFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBufferResetFlags.html)
