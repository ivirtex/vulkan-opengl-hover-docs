[**VkHdrSmpteSt209450GOOGLE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450GOOGLE.html) — specify SMPTE ST 2094-50 dynamic metadata

When the [`hdrSmpteSt209450`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-hdrSmpteSt209450) feature is enabled and [VkSurfaceCapabilitiesHdrSmpteSt209450GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesHdrSmpteSt209450GOOGLE.html)::`hdrSmpteSt209450Supported` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) for the swapchain’s surface, SMPTE ST 2094-50 dynamic metadata **can** be set to control the reproduction of content by including the `VkHdrSmpteSt209450GOOGLE` structure in the `pNext` chain of [VkHdrMetadataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrMetadataEXT.html).

The `VkHdrSmpteSt209450GOOGLE` structure is defined as:

```c
// Provided by VK_GOOGLE_hdr_smpte_st_209450_metadata
typedef struct VkHdrSmpteSt209450GOOGLE {
    VkStructureType sType;
    const void* pNext;
    size_t metadataSize;
    const void* pMetadata;
    VkHdrSmpteSt209450PowerPreferenceGOOGLE powerPreference;
} VkHdrSmpteSt209450GOOGLE;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `metadataSize` is the size in bytes of the buffer pointed to by `pMetadata`.
- `pMetadata` is a pointer to a buffer containing the `smpte_st_2094_50_application_info`() bitstream, as defined in Annex C.2.1 of SMPTE ST 2094-50. This data is copied during the call to [vkSetHdrMetadataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetHdrMetadataEXT.html), and the buffer may be modified or freed after the call. No validation is performed on the contents of this buffer.
- `powerPreference` is a [VkHdrSmpteSt209450PowerPreferenceGOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450PowerPreferenceGOOGLE.html) value allowing an application to suggest a trade-off between color accuracy and power consumption.

## Description

> The SMPTE ST 2094-50 metadata is intended to be used as defined in the SMPTE ST 2094-50 specification. The validity and use of this data is outside the scope of Vulkan.

## See Also

[VK\_GOOGLE\_hdr\_smpte\_st\_209450\_metadata](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GOOGLE_hdr_smpte_st_209450_metadata.html), [VkHdrSmpteSt209450PowerPreferenceGOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450PowerPreferenceGOOGLE.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
