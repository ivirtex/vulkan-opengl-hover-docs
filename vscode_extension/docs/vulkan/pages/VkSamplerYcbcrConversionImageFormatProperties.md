[**VkSamplerYcbcrConversionImageFormatProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionImageFormatProperties.html) — Structure specifying combined image sampler descriptor count for multi-planar images

To determine the number of [descriptors](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors) required to support an image format for sampled images with [Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion), add [VkSamplerYcbcrConversionImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionImageFormatProperties.html) to the `pNext` chain of the [VkImageFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatProperties2.html) structure in a call to `vkGetPhysicalDeviceImageFormatProperties2`.

The `VkSamplerYcbcrConversionImageFormatProperties` structure is defined as:

```c
// Provided by VK_VERSION_1_1
typedef struct VkSamplerYcbcrConversionImageFormatProperties {
    VkStructureType sType;
    void* pNext;
    uint32_t combinedImageSamplerDescriptorCount;
} VkSamplerYcbcrConversionImageFormatProperties;
```

```c
// Provided by VK_KHR_sampler_ycbcr_conversion
// Equivalent to VkSamplerYcbcrConversionImageFormatProperties
typedef VkSamplerYcbcrConversionImageFormatProperties VkSamplerYcbcrConversionImageFormatPropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `combinedImageSamplerDescriptorCount` is the number of [descriptors](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors) that the implementation uses to access a sampled image with [Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion).

## Description

`combinedImageSamplerDescriptorCount` is a number between 1 and the number of planes in the format.

The size an image descriptor with a [VkSamplerYcbcrConversionInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionInfo.html) structure consumes in the resource heap is multiplied by the `combinedImageSamplerDescriptorCount` of its format. These images are sampled with embedded samplers and therefore do not consume space in the sampler heap.

For descriptor buffers or descriptor sets, each combined image sampler descriptor binding with a layout that includes at least one immutable Y′CBCR conversion sampler will internally use a number of descriptors equal to the maximum `combinedImageSamplerDescriptorCount` of the formats of all the immutable Y′CBCR conversion samplers in that binding.

This expanded number of descriptors will be consumed from the descriptor pool when a descriptor set is allocated, and counts towards the `maxDescriptorSetSamplers`, `maxDescriptorSetSampledImages`, `maxPerStageDescriptorSamplers`, and `maxPerStageDescriptorSampledImages` limits.

> All descriptors in a binding use the same expanded number of descriptors to allow implementations to use a uniform stride for dynamic indexing.
>
> For example, consider a descriptor set layout binding with two immutable Y′CBCR samplers with formats that have `VkSamplerYcbcrConversionImageFormatProperties`::`combinedImageSamplerDescriptorCount` values of `2` and `3` respectively. The maximum `combinedImageSamplerDescriptorCount` for this binding layout is therefore `3`.
>
> If there are `3` descriptors in a descriptor set binding with this layout, including one descriptor without an immutable Y′CBCR sampler, the binding will consume `9` combined image sampler descriptors from the descriptor pool.
>
> For descriptor heaps, the application explicitly maps the descriptor binding to a heap offset with [VkDescriptorSetAndBindingMappingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetAndBindingMappingEXT.html) and **should** make similar calculations as it **must** offset each element in the binding correctly.

Instead of querying all the potential formats that an application might use, it **can** use [VkPhysicalDeviceMaintenance6Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6Properties.html)::`maxCombinedImageSamplerDescriptorCount` property to determine the maximum `combinedImageSamplerDescriptorCount` for all formats the implementation supports.

## See Also

[VK\_KHR\_sampler\_ycbcr\_conversion](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_sampler_ycbcr_conversion.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
