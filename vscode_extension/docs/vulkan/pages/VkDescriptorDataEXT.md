[**VkDescriptorDataEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorDataEXT.html) — Structure specifying descriptor data

Data describing the descriptor is passed in a `VkDescriptorDataEXT` structure:

> This functionality is superseded by [VK\_EXT\_descriptor\_heap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_heap.html). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-descriptor-sets) for more information.

```c
// Provided by VK_EXT_descriptor_buffer
typedef union VkDescriptorDataEXT {
    const VkSampler*                     pSampler;
    const VkDescriptorImageInfo*         pCombinedImageSampler;
    const VkDescriptorImageInfo*         pInputAttachmentImage;
    const VkDescriptorImageInfo*         pSampledImage;
    const VkDescriptorImageInfo*         pStorageImage;
    const VkDescriptorAddressInfoEXT*    pUniformTexelBuffer;
    const VkDescriptorAddressInfoEXT*    pStorageTexelBuffer;
    const VkDescriptorAddressInfoEXT*    pUniformBuffer;
    const VkDescriptorAddressInfoEXT*    pStorageBuffer;
    VkDeviceAddress                      accelerationStructure;
} VkDescriptorDataEXT;
```

## Members

- `pSampler` is a pointer to a [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html) handle specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- `pCombinedImageSampler` is a pointer to a [VkDescriptorImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorImageInfo.html) structure specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- `pInputAttachmentImage` is a pointer to a [VkDescriptorImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorImageInfo.html) structure specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_INPUT\_ATTACHMENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- `pSampledImage` is a pointer to a [VkDescriptorImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorImageInfo.html) structure specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- `pStorageImage` is a pointer to a [VkDescriptorImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorImageInfo.html) structure specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- `pUniformTexelBuffer` is a pointer to a [VkDescriptorAddressInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorAddressInfoEXT.html) structure specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- `pStorageTexelBuffer` is a pointer to a [VkDescriptorAddressInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorAddressInfoEXT.html) structure specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_STORAGE\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- `pUniformBuffer` is a pointer to a [VkDescriptorAddressInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorAddressInfoEXT.html) structure specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- `pStorageBuffer` is a pointer to a [VkDescriptorAddressInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorAddressInfoEXT.html) structure specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.
- `accelerationStructure` is the address of a [VkAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureKHR.html) specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor , or a [VkAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureNV.html) handle specifying the parameters of a [VK\_DESCRIPTOR\_TYPE\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) descriptor.

## Description

If the [`nullDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nullDescriptor) feature is enabled, `pSampledImage`, `pStorageImage`, `pUniformTexelBuffer`, `pStorageTexelBuffer`, `pUniformBuffer`, and `pStorageBuffer` **can** each be `NULL`. Loads from a null descriptor return zero values and stores and atomics to a null descriptor are discarded.

If the [`nullDescriptor`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-nullDescriptor) feature is enabled, `accelerationStructure` **can** be `0`. A null acceleration structure descriptor results in the miss shader being invoked.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorDataEXT.html#_description)

## See Also

[VK\_EXT\_descriptor\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_descriptor_buffer.html), [VkDescriptorAddressInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorAddressInfoEXT.html), [VkDescriptorGetInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorGetInfoEXT.html), [VkDescriptorImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorImageInfo.html), [VkDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceAddress.html), [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html)
