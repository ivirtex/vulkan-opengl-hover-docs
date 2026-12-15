[**VK_QCOM_tile_properties**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_properties.html) — device extension

## Description

This extension allows an application to query the tile properties. This extension supports both renderpasses and dynamic rendering.

## New Commands

- [vkGetDynamicRenderingTilePropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDynamicRenderingTilePropertiesQCOM.html)
- [vkGetFramebufferTilePropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetFramebufferTilePropertiesQCOM.html)

## New Structures

- [VkTilePropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTilePropertiesQCOM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceTilePropertiesFeaturesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTilePropertiesFeaturesQCOM.html)

If [VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html) or [Vulkan Version 1.3](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.3) is supported:

- [VkRenderingInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfoKHR.html)

## New Enum Constants

- `VK_QCOM_TILE_PROPERTIES_EXTENSION_NAME`
- `VK_QCOM_TILE_PROPERTIES_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TILE\_PROPERTIES\_FEATURES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TILE\_PROPERTIES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
