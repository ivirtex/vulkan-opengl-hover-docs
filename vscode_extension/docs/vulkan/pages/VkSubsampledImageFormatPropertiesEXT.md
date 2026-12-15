[**VkSubsampledImageFormatPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubsampledImageFormatPropertiesEXT.html) — Structure specifying image descriptor count for subsampled images

To determine the number of image descriptors required to support a subsampled image created with [VK\_IMAGE\_CREATE\_SUBSAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), add [VkSubsampledImageFormatPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubsampledImageFormatPropertiesEXT.html) to the `pNext` chain of the [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html) structure in a call to `vkGetPhysicalDeviceImageFormatProperties2`.

The `VkSubsampledImageFormatPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_descriptor_heap with VK_EXT_fragment_density_map
typedef struct VkSubsampledImageFormatPropertiesEXT {
    VkStructureType sType;
    const void* pNext;
    uint32_t subsampledImageDescriptorCount;
} VkSubsampledImageFormatPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `subsampledImageDescriptorCount` is the number of image descriptors that the implementation uses to access the image.

## See Also

[VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html), [VK\_EXT\_fragment\_density\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
