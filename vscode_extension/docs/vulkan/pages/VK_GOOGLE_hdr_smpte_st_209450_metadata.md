[**VK_GOOGLE_hdr_smpte_st_209450_metadata**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_GOOGLE_hdr_smpte_st_209450_metadata.html) — device extension

## Description

This extension provides a mechanism for an application to attach SMPTE ST 2094-50 dynamic metadata to a swapchain via the `VkHdrSmpteSt209450GOOGLE` structure.

The SMPTE ST 2094-50 standard defines dynamic metadata for use in high dynamic range (HDR) image sequences. This metadata provides information for tone mapping of image content to displays characterized by their HDR headroom.

## New Structures

- Extending [VkHdrMetadataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrMetadataEXT.html):

  - [VkHdrSmpteSt209450GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450GOOGLE.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceHdrSmpteSt209450FeaturesGOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceHdrSmpteSt209450FeaturesGOOGLE.html)
- Extending [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html):

  - [VkSurfaceCapabilitiesHdrSmpteSt209450GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesHdrSmpteSt209450GOOGLE.html)

## New Enums

- [VkHdrSmpteSt209450PowerPreferenceGOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkHdrSmpteSt209450PowerPreferenceGOOGLE.html)

## New Enum Constants

- `VK_GOOGLE_HDR_SMPTE_ST_209450_METADATA_EXTENSION_NAME`
- `VK_GOOGLE_HDR_SMPTE_ST_209450_METADATA_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_HDR\_SMPTE\_ST\_209450\_GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_HDR\_SMPTE\_ST\_209450\_FEATURES\_GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SURFACE\_CAPABILITIES\_HDR\_SMPTE\_ST\_209450\_GOOGLE](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
