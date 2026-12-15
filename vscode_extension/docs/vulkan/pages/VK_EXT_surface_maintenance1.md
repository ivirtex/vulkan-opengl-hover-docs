[**VK_EXT_surface_maintenance1**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_surface_maintenance1.html) — instance extension

## Description

`VK_EXT_surface_maintenance1` adds a collection of window system integration features that were intentionally left out or overlooked in the original `VK_KHR_surface` extension.

The new features are as follows:

- Allow querying number of min/max images from a surface for a particular presentation mode.
- Allow querying a surface’s scaled presentation capabilities.
- Allow querying a surface for the set of presentation modes which can be easily switched between without requiring swapchain recreation.

## Promotion to `VK_KHR_surface_maintenance1`

All functionality in this extension is included in `VK_KHR_surface_maintenance1`, with the suffix changed to KHR. The original type, enum, and command names are still available as aliases of the KHR functionality.

## New Structures

- Extending [VkPhysicalDeviceSurfaceInfo2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSurfaceInfo2KHR.html):

  - [VkSurfacePresentModeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeEXT.html)
- Extending [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html):

  - [VkSurfacePresentModeCompatibilityEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentModeCompatibilityEXT.html)
  - [VkSurfacePresentScalingCapabilitiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfacePresentScalingCapabilitiesEXT.html)

## New Enums

- [VkPresentGravityFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagBitsEXT.html)
- [VkPresentScalingFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentScalingFlagBitsEXT.html)

## New Bitmasks

- [VkPresentGravityFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentGravityFlagsEXT.html)
- [VkPresentScalingFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentScalingFlagsEXT.html)

## New Enum Constants

- `VK_EXT_SURFACE_MAINTENANCE_1_EXTENSION_NAME`
- `VK_EXT_SURFACE_MAINTENANCE_1_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_SURFACE\_PRESENT\_MODE\_COMPATIBILITY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SURFACE\_PRESENT\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SURFACE\_PRESENT\_SCALING\_CAPABILITIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
