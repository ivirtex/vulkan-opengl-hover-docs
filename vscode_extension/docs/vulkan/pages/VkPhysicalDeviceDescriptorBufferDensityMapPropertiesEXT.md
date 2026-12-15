[**VkPhysicalDeviceDescriptorBufferDensityMapPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDescriptorBufferDensityMapPropertiesEXT.html) — Structure describing descriptor buffer density map properties supported by an implementation

The `VkPhysicalDeviceDescriptorBufferDensityMapPropertiesEXT` structure is defined as:

> This functionality is superseded by [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-descriptor-sets) for more information.

```c
// Provided by VK_EXT_descriptor_buffer with VK_EXT_fragment_density_map
typedef struct VkPhysicalDeviceDescriptorBufferDensityMapPropertiesEXT {
    VkStructureType    sType;
    void*              pNext;
    size_t             combinedImageSamplerDensityMapDescriptorSize;
} VkPhysicalDeviceDescriptorBufferDensityMapPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `combinedImageSamplerDensityMapDescriptorSize` indicates the size in bytes of a [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor when creating the descriptor with [VK\_SAMPLER\_CREATE\_SUBSAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html) set.

## Description

If the `VkPhysicalDeviceDescriptorBufferDensityMapPropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html), [VK\_EXT\_fragment\_density\_map](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
