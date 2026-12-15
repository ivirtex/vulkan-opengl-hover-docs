[**VK_AMD_display_native_hdr**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_display_native_hdr.html) — device extension

## Description

This extension introduces the following display native HDR features to Vulkan:

- A new [VkColorSpaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html) enum for setting the native display color space. For example, this color space would be set by the swapchain to use the native color space in Freesync2 displays.
- Local dimming control

## New Commands

- [vkSetLocalDimmingAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetLocalDimmingAMD.html)

## New Structures

- Extending [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html):

  - [VkDisplayNativeHdrSurfaceCapabilitiesAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayNativeHdrSurfaceCapabilitiesAMD.html)
- Extending [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html):

  - [VkSwapchainDisplayNativeHdrCreateInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainDisplayNativeHdrCreateInfoAMD.html)

## New Enum Constants

- `VK_AMD_DISPLAY_NATIVE_HDR_EXTENSION_NAME`
- `VK_AMD_DISPLAY_NATIVE_HDR_SPEC_VERSION`
- Extending [VkColorSpaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html):

  - [VK\_COLOR\_SPACE\_DISPLAY\_NATIVE\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkColorSpaceKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_NATIVE\_HDR\_SURFACE\_CAPABILITIES\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SWAPCHAIN\_DISPLAY\_NATIVE\_HDR\_CREATE\_INFO\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Examples

None.
