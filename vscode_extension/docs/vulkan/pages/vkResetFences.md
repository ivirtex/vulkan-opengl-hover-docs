[**vkResetFences**](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetFences.html) — Resets one or more fence objects

To set the state of fences to unsignaled from the host, call:

```c
// Provided by VK_VERSION_1_0
VkResult vkResetFences(
    VkDevice device,
    uint32_t fenceCount,
    const VkFence* pFences);
```

## Parameters

- `device` is the logical device that owns the fences.
- `fenceCount` is the number of fences to reset.
- `pFences` is a pointer to an array of fence handles to reset.

## Description

If any member of `pFences` currently has its [payload imported](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-fences-importing) with temporary permanence, that fence’s prior permanent payload is first restored. The remaining operations described therefore operate on the restored payload.

When [vkResetFences](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetFences.html) is executed on the host, it defines a *fence unsignal operation* for each fence, which resets the fence to the unsignaled state.

If any member of `pFences` is already in the unsignaled state when [vkResetFences](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetFences.html) is executed, then [vkResetFences](https://docs.vulkan.org/refpages/latest/refpages/source/vkResetFences.html) has no effect on that fence.

### Valid Usage

- Each element of `pFences` **must** not be currently associated with any queue command that has not yet completed execution on that queue

### Host Synchronization

- Host access to each member of `pFences` **must** be externally synchronized

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkFence](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html)
