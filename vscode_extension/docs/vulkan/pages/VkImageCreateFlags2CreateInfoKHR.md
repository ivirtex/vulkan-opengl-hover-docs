[**VkImageCreateFlags2CreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2CreateInfoKHR.html) — Extended image create flags

The `VkImageCreateFlags2CreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_extended_flags
typedef struct VkImageCreateFlags2CreateInfoKHR {
    VkStructureType sType;
    void* pNext;
    VkImageCreateFlags2KHR flags;
} VkImageCreateFlags2CreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkImageCreateFlagBits2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifying creation flags of the image.

## Description

If this structure is included in the `pNext` chain of an image creation structure, `flags` is used instead of the corresponding `flags` value passed in that creation structure, allowing additional create flags to be specified.

If this structure is included in the `pNext` chain of a query structure including [VkImageCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags.html), the create flags of the image are returned in `flags` of this structure, allowing additional create flags to be queried. The flags representable in [VkImageCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags.html) are still returned in the query structure in this case.

## See Also

[VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html), [VkImageCreateFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2KHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
