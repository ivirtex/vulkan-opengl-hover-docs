[**vkDestroyTensorViewARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyTensorViewARM.html) — Destroy a tensor view object

To destroy a tensor view, call:

```c
// Provided by VK_ARM_tensors
void vkDestroyTensorViewARM(
    VkDevice device,
    VkTensorViewARM tensorView,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the tensor view.
- `tensorView` is the tensor view to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- All submitted commands that refer to `tensorView` **must** have completed execution
- If `VkAllocationCallbacks` were provided when `tensorView` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `tensorView` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `tensorView` **must** be externally synchronized

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewARM.html)
