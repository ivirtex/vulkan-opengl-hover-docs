[**VkImageFormatConstraintsInfoFUCHSIA**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatConstraintsInfoFUCHSIA.html) — Structure image-based buffer collection constraints

The `VkImageFormatConstraintsInfoFUCHSIA` structure is defined as:

```c
// Provided by VK_FUCHSIA_buffer_collection
typedef struct VkImageFormatConstraintsInfoFUCHSIA {
    VkStructureType sType;
    const void* pNext;
    VkImageCreateInfo imageCreateInfo;
    VkFormatFeatureFlags requiredFormatFeatures;
    VkImageFormatConstraintsFlagsFUCHSIA flags;
    uint64_t sysmemPixelFormat;
    uint32_t colorSpaceCount;
    const VkSysmemColorSpaceFUCHSIA* pColorSpaces;
} VkImageFormatConstraintsInfoFUCHSIA;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure
- `imageCreateInfo` is the [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html) used to create a [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) that is to use memory from the [VkBufferCollectionFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionFUCHSIA.html)
- `requiredFormatFeatures` is a bitmask of [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html) specifying required features of the buffers in the buffer collection
- `flags` is reserved for future use
- `sysmemPixelFormat` is a `PixelFormatType` value from the `fuchsia.sysmem/image_formats.fidl` FIDL interface
- `colorSpaceCount` is the element count of `pColorSpaces`
- `pColorSpaces` is a pointer to an array of [VkSysmemColorSpaceFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkSysmemColorSpaceFUCHSIA.html) structs of size `colorSpaceCount`

## See Also

[VK\_FUCHSIA\_buffer\_collection](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FUCHSIA_buffer_collection.html), [VkFormatFeatureFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags.html), [VkImageConstraintsInfoFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageConstraintsInfoFUCHSIA.html), [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html), [VkImageFormatConstraintsFlagsFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageFormatConstraintsFlagsFUCHSIA.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkSysmemColorSpaceFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkSysmemColorSpaceFUCHSIA.html)
