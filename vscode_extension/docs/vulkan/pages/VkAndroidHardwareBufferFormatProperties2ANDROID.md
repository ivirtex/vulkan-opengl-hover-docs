[**VkAndroidHardwareBufferFormatProperties2ANDROID**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferFormatProperties2ANDROID.html) — Structure describing the image format properties of an Android hardware buffer

The format properties of an Android hardware buffer **can** be obtained by including a `VkAndroidHardwareBufferFormatProperties2ANDROID` structure in the `pNext` chain of the [VkAndroidHardwareBufferPropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidHardwareBufferPropertiesANDROID.html) structure passed to [vkGetAndroidHardwareBufferPropertiesANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetAndroidHardwareBufferPropertiesANDROID.html). This structure is defined as:

```c
// Provided by VK_ANDROID_external_memory_android_hardware_buffer with VK_KHR_format_feature_flags2 or VK_VERSION_1_3
typedef struct VkAndroidHardwareBufferFormatProperties2ANDROID {
    VkStructureType sType;
    void* pNext;
    VkFormat format;
    uint64_t externalFormat;
    VkFormatFeatureFlags2 formatFeatures;
    VkComponentMapping samplerYcbcrConversionComponents;
    VkSamplerYcbcrModelConversion suggestedYcbcrModel;
    VkSamplerYcbcrRange suggestedYcbcrRange;
    VkChromaLocation suggestedXChromaOffset;
    VkChromaLocation suggestedYChromaOffset;
} VkAndroidHardwareBufferFormatProperties2ANDROID;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `format` is the Vulkan format corresponding to the Android hardware buffer’s format, or [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) if there is not an equivalent Vulkan format.
- `externalFormat` is an implementation-defined external format identifier for use with [VkExternalFormatANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFormatANDROID.html). It **must** not be zero.
- `formatFeatures` describes the capabilities of this external format when used with an image bound to memory imported from `buffer`.
- `samplerYcbcrConversionComponents` is the component swizzle that **should** be used in [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html).
- `suggestedYcbcrModel` is a suggested color model to use in the [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html).
- `suggestedYcbcrRange` is a suggested numerical value range to use in [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html).
- `suggestedXChromaOffset` is a suggested X chroma offset to use in [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html).
- `suggestedYChromaOffset` is a suggested Y chroma offset to use in [VkSamplerYcbcrConversionCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversionCreateInfo.html).

## Description

The bits reported in `formatFeatures` **must** include the bits reported in the corresponding fields of `VkAndroidHardwareBufferFormatPropertiesANDROID`::`formatFeatures`.

## See Also

[VK\_ANDROID\_external\_memory\_android\_hardware\_buffer](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ANDROID_external_memory_android_hardware_buffer.html), [VK\_KHR\_format\_feature\_flags2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_format_feature_flags2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkChromaLocation](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocation.html), [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkFormatFeatureFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags2.html), [VkSamplerYcbcrModelConversion](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversion.html), [VkSamplerYcbcrRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRange.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
