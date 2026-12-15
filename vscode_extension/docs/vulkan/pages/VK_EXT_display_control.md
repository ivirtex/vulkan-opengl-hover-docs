[**VK_EXT_display_control**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_control.html) — device extension

## Description

This extension defines a set of utility functions for use with the `VK_KHR_display` and `VK_KHR_display_swapchain` extensions.

## New Commands

- [vkDisplayPowerControlEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkDisplayPowerControlEXT.html)
- [vkGetSwapchainCounterEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainCounterEXT.html)
- [vkRegisterDeviceEventEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkRegisterDeviceEventEXT.html)
- [vkRegisterDisplayEventEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkRegisterDisplayEventEXT.html)

## New Structures

- [VkDeviceEventInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventInfoEXT.html)
- [VkDisplayEventInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayEventInfoEXT.html)
- [VkDisplayPowerInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerInfoEXT.html)
- Extending [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html):

  - [VkSwapchainCounterCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCounterCreateInfoEXT.html)

## New Enums

- [VkDeviceEventTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventTypeEXT.html)
- [VkDisplayEventTypeEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayEventTypeEXT.html)
- [VkDisplayPowerStateEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerStateEXT.html)

## New Enum Constants

- `VK_EXT_DISPLAY_CONTROL_EXTENSION_NAME`
- `VK_EXT_DISPLAY_CONTROL_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DEVICE\_EVENT\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_EVENT\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DISPLAY\_POWER\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SWAPCHAIN\_COUNTER\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
