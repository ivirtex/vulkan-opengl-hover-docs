[**vkDestroyTensorARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyTensorARM.html) — Destroy a tensor object

To destroy a tensor, call:

```c
// Provided by VK_ARM_tensors
void vkDestroyTensorARM(
    VkDevice device,
    VkTensorARM tensor,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the tensor.
- `tensor` is the tensor to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `tensor`, either directly or via a `VkTensorViewARM`, **must** have completed execution
- If `VkAllocationCallbacks` were provided when `tensor` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `tensor` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `tensor` **must** be externally synchronized

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html)
