[**vkGetImageSparseMemoryRequirements2**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetImageSparseMemoryRequirements2.html) — Query the memory requirements for a sparse image

To query sparse memory requirements for an image, call:

```c
// Provided by VK_VERSION_1_1
void vkGetImageSparseMemoryRequirements2(
    VkDevice device,
    const VkImageSparseMemoryRequirementsInfo2* pInfo,
    uint32_t* pSparseMemoryRequirementCount,
    VkSparseImageMemoryRequirements2* pSparseMemoryRequirements);
```

```c
// Provided by VK_KHR_get_memory_requirements2
// Equivalent to vkGetImageSparseMemoryRequirements2
void vkGetImageSparseMemoryRequirements2KHR(
    VkDevice device,
    const VkImageSparseMemoryRequirementsInfo2* pInfo,
    uint32_t* pSparseMemoryRequirementCount,
    VkSparseImageMemoryRequirements2* pSparseMemoryRequirements);
```

## Parameters

- `device` is the logical device that owns the image.
- `pInfo` is a pointer to a [VkImageSparseMemoryRequirementsInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSparseMemoryRequirementsInfo2.html) structure containing parameters required for the memory requirements query.
- `pSparseMemoryRequirementCount` is a pointer to an integer related to the number of sparse memory requirements available or queried, as described below.
- `pSparseMemoryRequirements` is either `NULL` or a pointer to an array of `VkSparseImageMemoryRequirements2` structures.

## See Also

[VK\_KHR\_get\_memory\_requirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_get_memory_requirements2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkImageSparseMemoryRequirementsInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSparseMemoryRequirementsInfo2.html), [VkSparseImageMemoryRequirements2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSparseImageMemoryRequirements2.html)
