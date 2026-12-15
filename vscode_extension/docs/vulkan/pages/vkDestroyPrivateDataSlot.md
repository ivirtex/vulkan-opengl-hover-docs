[**vkDestroyPrivateDataSlot**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyPrivateDataSlot.html) — Destroy a private data slot

To destroy a private data slot, call:

```c
// Provided by VK_VERSION_1_3
void vkDestroyPrivateDataSlot(
    VkDevice device,
    VkPrivateDataSlot privateDataSlot,
    const VkAllocationCallbacks* pAllocator);
```

```c
// Provided by VK_EXT_private_data
// Equivalent to vkDestroyPrivateDataSlot
void vkDestroyPrivateDataSlotEXT(
    VkDevice device,
    VkPrivateDataSlot privateDataSlot,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device associated with the creation of the object(s) holding the private data slot.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `privateDataSlot` is the private data slot to destroy.

### Valid Usage

- If `VkAllocationCallbacks` were provided when `privateDataSlot` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `privateDataSlot` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `privateDataSlot` **must** be externally synchronized

## See Also

[VK\_EXT\_private\_data](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_private_data.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html)
