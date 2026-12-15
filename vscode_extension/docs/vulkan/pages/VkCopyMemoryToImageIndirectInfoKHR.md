[**VkCopyMemoryToImageIndirectInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageIndirectInfoKHR.html) — Parameters describing indirect image copy parameters

The [VkCopyMemoryToImageIndirectInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageIndirectInfoKHR.html) structure is defined as:

```c
// Provided by VK_KHR_copy_memory_indirect
typedef struct VkCopyMemoryToImageIndirectInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkAddressCopyFlagsKHR srcCopyFlags;
    uint32_t copyCount;
    VkStridedDeviceAddressRangeKHR copyAddressRange;
    VkImage dstImage;
    VkImageLayout dstImageLayout;
    const VkImageSubresourceLayers* pImageSubresources;
} VkCopyMemoryToImageIndirectInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcCopyFlags` is a [VkAddressCopyFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCopyFlagsKHR.html) value defining the copy flags for the source address range.
- `copyCount` is the number of copies to execute, and **can** be zero.
- `copyAddressRange` is a memory region specifying the copy parameters. It is laid out as an array of [VkCopyMemoryToImageIndirectCommandKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageIndirectCommandKHR.html) structures.
- `dstImage` is the destination image.
- `dstImageLayout` is the layout of the destination image subresources for the copy.
- `pImageSubresources` is a pointer to an array of `copyCount` [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html) structures, specifying the image subresources of the destination image data for the copy operation.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyMemoryToImageIndirectInfoKHR.html#_description)

## See Also

[VK\_KHR\_copy\_memory\_indirect](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_memory_indirect.html), [VkAddressCopyFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAddressCopyFlagsKHR.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkImageSubresourceLayers](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSubresourceLayers.html), [VkStridedDeviceAddressRangeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStridedDeviceAddressRangeKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdCopyMemoryToImageIndirectKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToImageIndirectKHR.html)
