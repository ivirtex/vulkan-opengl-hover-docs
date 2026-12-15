[**VkDescriptorPoolSize**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolSize.html) — Structure specifying descriptor pool size

The `VkDescriptorPoolSize` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkDescriptorPoolSize {
    VkDescriptorType type;
    uint32_t descriptorCount;
} VkDescriptorPoolSize;
```

## Members

- `type` is the type of descriptor.
- `descriptorCount` is the number of descriptors of that type to allocate. If `type` is [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) then `descriptorCount` is the number of bytes to allocate for descriptors of this type.

## Description

> When creating a descriptor pool that will contain descriptors for combined image samplers with [Y′CBCR conversion](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#samplers-YCbCr-conversion), an application needs to account for non-trivial descriptor consumption when choosing the `descriptorCount` value, as indicated by [VkSamplerYcbcrConversionImageFormatProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionImageFormatProperties.html)::`combinedImageSamplerDescriptorCount`.
>
> For simplicity, the application **can** use the [VkPhysicalDeviceMaintenance6Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance6Properties.html)::`maxCombinedImageSamplerDescriptorCount` property to conservatively size the `descriptorCount` value instead of querying `combinedImageSamplerDescriptorCount` for each format.
>
> Applications **must** use `maxCombinedImageSamplerDescriptorCount` to size the `descriptorCount` value for image samplers with an [Android external format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-external-android-hardware-buffer-external-formats) as it is not possible to query `combinedImageSamplerDescriptorCount` for those formats.

### Valid Usage

- `descriptorCount` **must** be greater than `0`
- If `type` is [VK\_DESCRIPTOR\_TYPE\_INLINE\_UNIFORM\_BLOCK](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) then `descriptorCount` **must** be a multiple of `4`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPoolCreateInfo.html), [VkDescriptorType](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html)
