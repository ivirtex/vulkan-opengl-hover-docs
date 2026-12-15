[**VkImageConstraintsInfoFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageConstraintsInfoFUCHSIA.html) — Structure of image-based buffer collection constraints

The `VkImageConstraintsInfoFUCHSIA` structure is defined as:

```c
// Provided by VK_FUCHSIA_buffer_collection
typedef struct VkImageConstraintsInfoFUCHSIA {
    VkStructureType sType;
    const void* pNext;
    uint32_t formatConstraintsCount;
    const VkImageFormatConstraintsInfoFUCHSIA* pFormatConstraints;
    VkBufferCollectionConstraintsInfoFUCHSIA bufferCollectionConstraints;
    VkImageConstraintsInfoFlagsFUCHSIA flags;
} VkImageConstraintsInfoFUCHSIA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `formatConstraintsCount` is the number of elements in `pFormatConstraints`.
- `pFormatConstraints` is a pointer to an array of [VkImageFormatConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatConstraintsInfoFUCHSIA.html) structures of size `formatConstraintsCount` that is used to further constrain buffer collection format selection for image-based buffer collections.
- `bufferCollectionConstraints` is a [VkBufferCollectionConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionConstraintsInfoFUCHSIA.html) structure used to supply parameters for the negotiation and allocation for buffer-based buffer collections.
- `flags` is a [VkImageConstraintsInfoFlagBitsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageConstraintsInfoFlagBitsFUCHSIA.html) value specifying hints about the type of memory Sysmem should allocate for the buffer collection.

### Valid Usage

- All elements of `pFormatConstraints` **must** have at least one bit set in its [VkImageFormatConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatConstraintsInfoFUCHSIA.html)::`requiredFormatFeatures`
- If `pFormatConstraints->imageCreateInfo->usage` contains [VK\_IMAGE\_USAGE\_SAMPLED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html), then `pFormatConstraints->requiredFormatFeatures` **must** contain [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- If `pFormatConstraints->imageCreateInfo->usage` contains [VK\_IMAGE\_USAGE\_STORAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html), then `pFormatConstraints->requiredFormatFeatures` **must** contain [VK\_FORMAT\_FEATURE\_STORAGE\_IMAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- If `pFormatConstraints->imageCreateInfo->usage` contains [VK\_IMAGE\_USAGE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html), then `pFormatConstraints->requiredFormatFeatures` **must** contain [VK\_FORMAT\_FEATURE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- If `pFormatConstraints->imageCreateInfo->usage` contains [VK\_IMAGE\_USAGE\_DEPTH\_STENCIL\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html), then `pFormatConstraints->requiredFormatFeatures` **must** contain [VK\_FORMAT\_FEATURE\_DEPTH\_STENCIL\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- If `pFormatConstraints->imageCreateInfo->usage` contains [VK\_IMAGE\_USAGE\_INPUT\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html), then `pFormatConstraints->requiredFormatFeatures` **must** contain at least one of [VK\_FORMAT\_FEATURE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) or [VK\_FORMAT\_FEATURE\_DEPTH\_STENCIL\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)
- If the [`attachmentFragmentShadingRate`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-attachmentFragmentShadingRate) feature is enabled, and `pFormatConstraints->imageCreateInfo->usage` contains [VK\_IMAGE\_USAGE\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html), then `pFormatConstraints->requiredFormatFeatures` **must** contain [VK\_FORMAT\_FEATURE\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)

## See Also

[VK\_FUCHSIA\_buffer\_collection](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_buffer_collection.html), [VkBufferCollectionConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionConstraintsInfoFUCHSIA.html), [VkImageConstraintsInfoFlagsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageConstraintsInfoFlagsFUCHSIA.html), [VkImageFormatConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatConstraintsInfoFUCHSIA.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkSetBufferCollectionImageConstraintsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetBufferCollectionImageConstraintsFUCHSIA.html)
