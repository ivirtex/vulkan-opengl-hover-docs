[**VK_EXT_frame_boundary**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_frame_boundary.html) — device extension

## Description

[VK\_EXT\_frame\_boundary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_frame_boundary.html) is a device extension that helps **tools** (such as debuggers) to group queue submissions per frames in non-trivial scenarios, typically when [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html) is not a relevant frame boundary delimiter.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceFrameBoundaryFeaturesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFrameBoundaryFeaturesEXT.html)
- Extending [VkSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo.html), [VkSubmitInfo2](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo2.html), [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html), [VkBindSparseInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindSparseInfo.html):

  - [VkFrameBoundaryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryEXT.html)

## New Enums

- [VkFrameBoundaryFlagBitsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryFlagBitsEXT.html)

## New Bitmasks

- [VkFrameBoundaryFlagsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryFlagsEXT.html)

## New Enum Constants

- `VK_EXT_FRAME_BOUNDARY_EXTENSION_NAME`
- `VK_EXT_FRAME_BOUNDARY_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_FRAME\_BOUNDARY\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_FRAME\_BOUNDARY\_FEATURES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
