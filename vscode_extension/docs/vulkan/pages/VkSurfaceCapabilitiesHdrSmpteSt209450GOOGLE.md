[**VkSurfaceCapabilitiesHdrSmpteSt209450GOOGLE**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesHdrSmpteSt209450GOOGLE.html) — Structure describing SMPTE ST 2094-50 dynamic metadata capabilities of a surface

The `VkSurfaceCapabilitiesHdrSmpteSt209450GOOGLE` structure is defined as:

```c
// Provided by VK_GOOGLE_hdr_smpte_st_209450_metadata
typedef struct VkSurfaceCapabilitiesHdrSmpteSt209450GOOGLE {
    VkStructureType sType;
    void* pNext;
    VkBool32 hdrSmpteSt209450Supported;
} VkSurfaceCapabilitiesHdrSmpteSt209450GOOGLE;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `hdrSmpteSt209450Supported` is a boolean describing whether the surface is able to support SMPTE ST 2094-50 dynamic metadata.

## Description

This structure **can** be included in the `pNext` chain of [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html) to determine support for SMPTE ST 2094-50 dynamic metadata on a surface. If `hdrSmpteSt209450Supported` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html), it indicates that attaching SMPTE ST 2094-50 dynamic metadata is not possible for this surface.

Applications **must** not attempt to include [VkHdrSmpteSt209450GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450GOOGLE.html) in the `pNext` chain of a [VkHdrMetadataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrMetadataEXT.html) for a swapchain created for a surface if `hdrSmpteSt209450Supported` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).

## See Also

[VK\_GOOGLE\_hdr\_smpte\_st\_209450\_metadata](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GOOGLE_hdr_smpte_st_209450_metadata.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
