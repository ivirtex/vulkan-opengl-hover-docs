[**VK_NV_display_stereo**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_display_stereo.html) — instance extension

## Description

This extension allows the application to choose which type of 3D stereo hardware it wants to use so the driver can configure it properly. This configuration is useful for swapchains created from display surfaces because some environments do not have an intermediate windowing system available for easy configuration. This extension will override any stereo type configuration in the windowing system.

For HDMI 3D, only some display modes support stereo rendering, and a new structure is needed to expose that information to the application.

## New Structures

- Extending [VkDisplayModeProperties2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeProperties2KHR.html):

  - [VkDisplayModeStereoPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeStereoPropertiesNV.html)
- Extending [VkDisplaySurfaceCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceCreateInfoKHR.html):

  - [VkDisplaySurfaceStereoCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoCreateInfoNV.html)

## New Enums

- [VkDisplaySurfaceStereoTypeNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplaySurfaceStereoTypeNV.html)

## New Enum Constants

- `VK_NV_DISPLAY_STEREO_EXTENSION_NAME`
- `VK_NV_DISPLAY_STEREO_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_MODE\_STEREO\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_SURFACE\_STEREO\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
