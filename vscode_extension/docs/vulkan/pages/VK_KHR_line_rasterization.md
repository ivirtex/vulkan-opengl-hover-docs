[**VK_KHR_line_rasterization**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_line_rasterization.html) — device extension

## Description

This extension adds some line rasterization features that are commonly used in CAD applications and supported in other APIs like OpenGL. Bresenham-style line rasterization is supported, smooth rectangular lines (coverage to alpha) are supported, and stippled lines are supported for all three line rasterization modes.

## New Commands

- [vkCmdSetLineStippleKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetLineStippleKHR.html)

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceLineRasterizationFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLineRasterizationFeaturesKHR.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceLineRasterizationPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLineRasterizationPropertiesKHR.html)
- Extending [VkPipelineRasterizationStateCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationStateCreateInfo.html):

  - [VkPipelineRasterizationLineStateCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineRasterizationLineStateCreateInfoKHR.html)

## New Enums

- [VkLineRasterizationModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeKHR.html)

## New Enum Constants

- `VK_KHR_LINE_RASTERIZATION_EXTENSION_NAME`
- `VK_KHR_LINE_RASTERIZATION_SPEC_VERSION`
- Extending [VkDynamicState](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html):

  - [VK\_DYNAMIC\_STATE\_LINE\_STIPPLE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- Extending [VkLineRasterizationMode](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationMode.html):

  - [VK\_LINE\_RASTERIZATION\_MODE\_BRESENHAM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html)
  - [VK\_LINE\_RASTERIZATION\_MODE\_DEFAULT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html)
  - [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html)
  - [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR\_SMOOTH\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_LINE\_RASTERIZATION\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_LINE\_RASTERIZATION\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PIPELINE\_RASTERIZATION\_LINE\_STATE\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.4

Functionality in this extension is included in core Vulkan 1.4 with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

When [Version 1.4](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.4) is supported, the [`bresenhamLines`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-bresenhamLines) feature must be supported.
