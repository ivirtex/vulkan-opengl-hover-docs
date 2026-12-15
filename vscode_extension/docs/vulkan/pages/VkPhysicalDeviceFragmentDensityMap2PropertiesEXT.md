[**VkPhysicalDeviceFragmentDensityMap2PropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentDensityMap2PropertiesEXT.html) — Structure describing additional fragment density map properties that can be supported by an implementation

The `VkPhysicalDeviceFragmentDensityMap2PropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_fragment_density_map2
typedef struct VkPhysicalDeviceFragmentDensityMap2PropertiesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 subsampledLoads;
    VkBool32 subsampledCoarseReconstructionEarlyAccess;
    uint32_t maxSubsampledArrayLayers;
    uint32_t maxDescriptorSetSubsampledSamplers;
} VkPhysicalDeviceFragmentDensityMap2PropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `subsampledLoads` specifies if performing image data read with load operations on subsampled attachments will be resampled to the fragment density of the render pass.
- `subsampledCoarseReconstructionEarlyAccess` specifies if performing image data read with samplers created with `flags` containing [VK\_SAMPLER\_CREATE\_SUBSAMPLED\_COARSE\_RECONSTRUCTION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html) in fragment shader will trigger additional reads during [VK\_PIPELINE\_STAGE\_VERTEX\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html).
- `maxSubsampledArrayLayers` is the maximum number of [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) array layers for usages supporting subsampled samplers.
- `maxDescriptorSetSubsampledSamplers` is the maximum number of subsampled samplers that **can** be included in a [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html).

## Description

If the `VkPhysicalDeviceFragmentDensityMap2PropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_EXT\_fragment\_density\_map2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
