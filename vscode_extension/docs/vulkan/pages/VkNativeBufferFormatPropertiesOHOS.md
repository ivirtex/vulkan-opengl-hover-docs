[**VkNativeBufferFormatPropertiesOHOS**](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferFormatPropertiesOHOS.html) — Structure describing the image format properties of an Open Harmony OS native buffer

To obtain format properties of an Open Harmony OS native buffer, include a `VkNativeBufferFormatPropertiesOHOS` structure in the `pNext` chain of the [VkNativeBufferPropertiesOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkNativeBufferPropertiesOHOS.html) structure passed to [vkGetNativeBufferPropertiesOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetNativeBufferPropertiesOHOS.html). The `VkNativeBufferFormatPropertiesOHOS` structure is defined as:

```c
// Provided by VK_OHOS_external_memory
typedef struct VkNativeBufferFormatPropertiesOHOS {
    VkStructureType sType;
    void* pNext;
    VkFormat format;
    uint64_t externalFormat;
    VkFormatFeatureFlags formatFeatures;
    VkComponentMapping samplerYcbcrConversionComponents;
    VkSamplerYcbcrModelConversion suggestedYcbcrModel;
    VkSamplerYcbcrRange suggestedYcbcrRange;
    VkChromaLocation suggestedXChromaOffset;
    VkChromaLocation suggestedYChromaOffset;
} VkNativeBufferFormatPropertiesOHOS;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `format` is the Vulkan format corresponding to the Open Harmony OS native buffer’s format, or [VK\_FORMAT\_UNDEFINED](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) if there is not an equivalent Vulkan format.
- `externalFormat` is an implementation-defined external format identifier for use with [VkExternalFormatOHOS](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalFormatOHOS.html).
- `formatFeatures` describes the capabilities of this external format when used with an image bound to memory imported from `buffer`.
- `samplerYcbcrConversionComponents` represents a set of [VkComponentSwizzle](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentSwizzle.html).
- `suggestedYcbcrModel` represents the color model.
- `suggestedYcbcrRange` represents the numerical value range.
- `suggestedXChromaOffset` represents the X chroma offset.
- `suggestedYChromaOffset` represents the Y chroma offset.

## See Also

[VK\_OHOS\_external\_memory](https://docs.vulkan.org/refpages/latest/refpages/source/VK_OHOS_external_memory.html), [VkChromaLocation](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocation.html), [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkFormatFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags.html), [VkSamplerYcbcrModelConversion](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversion.html), [VkSamplerYcbcrRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRange.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
