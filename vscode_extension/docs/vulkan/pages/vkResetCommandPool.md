[**vkResetCommandPool**](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetCommandPool.html) — Reset a command pool

To reset a command pool, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkResetCommandPool(
    VkDevice device,
    VkCommandPool commandPool,
    VkCommandPoolResetFlags flags);
```

## Parameters

- `device` is the logical device that owns the command pool.
- `commandPool` is the command pool to reset.
- `flags` is a bitmask of [VkCommandPoolResetFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolResetFlagBits.html) controlling the reset operation.

## Description

Resetting a command pool recycles all of the resources from all of the command buffers allocated from the command pool back to the command pool. All command buffers that have been allocated from the command pool are put in the [initial state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle).

Any primary command buffer allocated from another [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html) that is in the [recording or executable state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle) and has a secondary command buffer allocated from `commandPool` recorded into it, becomes [invalid](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle).

### Valid Usage

- All `VkCommandBuffer` objects allocated from `commandPool` **must** not be in the [pending state](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#commandbuffers-lifecycle)

### Host Synchronization

- Host access to `commandPool` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html), [VkCommandPoolResetFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolResetFlags.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
