[**vkCreatePrivateDataSlot**](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreatePrivateDataSlot.html) — Create a slot for private data storage

To create a private data slot, call:

```c
// Provided by VK_VERSION_1_3
VkResult vkCreatePrivateDataSlot(
    VkDevice device,
    const VkPrivateDataSlotCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkPrivateDataSlot* pPrivateDataSlot);
```

```c
// Provided by VK_EXT_private_data
// Equivalent to vkCreatePrivateDataSlot
VkResult vkCreatePrivateDataSlotEXT(
    VkDevice device,
    const VkPrivateDataSlotCreateInfo* pCreateInfo,
    const VkAllocationCallbacks* pAllocator,
    VkPrivateDataSlot* pPrivateDataSlot);
```

## Parameters

- `device` is the logical device associated with the creation of the object(s) holding the private data slot.
- `pCreateInfo` is a pointer to a [VkPrivateDataSlotCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateInfo.html) structure.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.
- `pPrivateDataSlot` is a pointer to a [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html) handle in which the resulting private data slot is returned.

### Valid Usage

- The [`privateData`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-privateData) feature **must** be enabled

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_private\_data](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_private_data.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html), [VkPrivateDataSlotCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlotCreateInfo.html)
