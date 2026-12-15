[**VkBufferCollectionPropertiesFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionPropertiesFUCHSIA.html) — Structure specifying the negotiated format chosen by Sysmem

The `VkBufferCollectionPropertiesFUCHSIA` structure is defined as:

```c
// Provided by VK_FUCHSIA_buffer_collection
typedef struct VkBufferCollectionPropertiesFUCHSIA {
    VkStructureType sType;
    void* pNext;
    uint32_t memoryTypeBits;
    uint32_t bufferCount;
    uint32_t createInfoIndex;
    uint64_t sysmemPixelFormat;
    VkFormatFeatureFlags formatFeatures;
    VkSysmemColorSpaceFUCHSIA sysmemColorSpaceIndex;
    VkComponentMapping samplerYcbcrConversionComponents;
    VkSamplerYcbcrModelConversion suggestedYcbcrModel;
    VkSamplerYcbcrRange suggestedYcbcrRange;
    VkChromaLocation suggestedXChromaOffset;
    VkChromaLocation suggestedYChromaOffset;
} VkBufferCollectionPropertiesFUCHSIA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure
- `memoryTypeBits` is a bitmask containing one bit set for every memory type which the buffer collection can be imported as buffer collection
- `bufferCount` is the number of buffers in the collection
- `createInfoIndex` as described in [Sysmem chosen create infos](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#sysmem-chosen-create-infos)
- `sysmemPixelFormat` is the Sysmem `PixelFormatType` as defined in `fuchsia.sysmem/image_formats.fidl`
- `formatFeatures` is a bitmask of [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) shared by the buffer collection
- `sysmemColorSpaceIndex` is a [VkSysmemColorSpaceFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkSysmemColorSpaceFUCHSIA.html) struct specifying the color space
- `samplerYcbcrConversionComponents` is a [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html) structure specifying the component mapping
- `suggestedYcbcrModel` is a [VkSamplerYcbcrModelConversion](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversion.html) value specifying the suggested Y′CBCR model
- `suggestedYcbcrRange` is a [VkSamplerYcbcrRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRange.html) value specifying the suggested Y′CBCR range
- `suggestedXChromaOffset` is a [VkChromaLocation](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocation.html) value specifying the suggested X chroma offset
- `suggestedYChromaOffset` is a [VkChromaLocation](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocation.html) value specifying the suggested Y chroma offset

## Description

`sysmemColorSpace` is only set for image-based buffer collections where the constraints were specified using [VkImageConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageConstraintsInfoFUCHSIA.html) in a call to [vkSetBufferCollectionImageConstraintsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionImageConstraintsFUCHSIA.html).

For image-based buffer collections, `createInfoIndex` will identify both the [VkImageConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageConstraintsInfoFUCHSIA.html)::`pImageCreateInfos` element and the [VkImageConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageConstraintsInfoFUCHSIA.html)::`pFormatConstraints` element chosen by Sysmem when [vkSetBufferCollectionImageConstraintsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionImageConstraintsFUCHSIA.html) was called. The value of `sysmemColorSpaceIndex` will be an index to one of the color spaces provided in the [VkImageFormatConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatConstraintsInfoFUCHSIA.html)::`pColorSpaces` array.

The implementation **must** have `formatFeatures` with all bits set that were set in [VkImageFormatConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatConstraintsInfoFUCHSIA.html)::`requiredFormatFeatures`, by the call to [vkSetBufferCollectionImageConstraintsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionImageConstraintsFUCHSIA.html), at `createInfoIndex` (other bits could be set as well).

## See Also

[VK\_FUCHSIA\_buffer\_collection](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_buffer_collection.html), [VkChromaLocation](https://docs.vulkan.org/refpages/latest/refpages/source/VkChromaLocation.html), [VkComponentMapping](https://docs.vulkan.org/refpages/latest/refpages/source/VkComponentMapping.html), [VkFormatFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags.html), [VkSamplerYcbcrModelConversion](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrModelConversion.html), [VkSamplerYcbcrRange](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrRange.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSysmemColorSpaceFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkSysmemColorSpaceFUCHSIA.html), [vkGetBufferCollectionPropertiesFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferCollectionPropertiesFUCHSIA.html)
