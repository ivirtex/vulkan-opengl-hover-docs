[**VK_EXT_fragment_density_map_offset**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_fragment_density_map_offset.html) — device extension

## Description

This extension allows an application to specify offsets to a fragment density map attachment, changing the framebuffer location where density values are applied to without having to regenerate the fragment density map.

## New Commands

- [vkCmdEndRendering2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndRendering2EXT.html)

## New Structures

- [VkRenderingEndInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingEndInfoEXT.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceFragmentDensityMapOffsetFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentDensityMapOffsetFeaturesEXT.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceFragmentDensityMapOffsetPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFragmentDensityMapOffsetPropertiesEXT.html)
- Extending [VkSubpassEndInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassEndInfo.html), [VkRenderingEndInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingEndInfoKHR.html):

  - [VkRenderPassFragmentDensityMapOffsetEndInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassFragmentDensityMapOffsetEndInfoEXT.html)

## New Enum Constants

- `VK_EXT_FRAGMENT_DENSITY_MAP_OFFSET_EXTENSION_NAME`
- `VK_EXT_FRAGMENT_DENSITY_MAP_OFFSET_SPEC_VERSION`
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_FRAGMENT\_DENSITY\_MAP\_OFFSET\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAGMENT\_DENSITY\_MAP\_OFFSET\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAGMENT\_DENSITY\_MAP\_OFFSET\_PROPERTIES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDERING\_END\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_RENDER\_PASS\_FRAGMENT\_DENSITY\_MAP\_OFFSET\_END\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
