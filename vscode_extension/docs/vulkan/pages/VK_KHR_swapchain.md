[**VK_KHR_swapchain**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_swapchain.html) — device extension

## Description

The `VK_KHR_swapchain` extension is the device-level companion to the `VK_KHR_surface` extension. It introduces [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html) objects, which provide the ability to present rendering results to a surface.

## New Object Types

- [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html)

## New Commands

- [vkAcquireNextImageKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireNextImageKHR.html)
- [vkCreateSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSwapchainKHR.html)
- [vkDestroySwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroySwapchainKHR.html)
- [vkGetSwapchainImagesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainImagesKHR.html)
- [vkQueuePresentKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html)

If [Vulkan Version 1.1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.1) is supported:

- [vkAcquireNextImage2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkAcquireNextImage2KHR.html)
- [vkGetDeviceGroupPresentCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceGroupPresentCapabilitiesKHR.html)
- [vkGetDeviceGroupSurfacePresentModesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceGroupSurfacePresentModesKHR.html)
- [vkGetPhysicalDevicePresentRectanglesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDevicePresentRectanglesKHR.html)

## New Structures

- [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html)
- [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html)

If [Vulkan Version 1.1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.1) is supported:

- [VkAcquireNextImageInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAcquireNextImageInfoKHR.html)
- [VkDeviceGroupPresentCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentCapabilitiesKHR.html)
- Extending [VkBindImageMemoryInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfo.html):

  - [VkBindImageMemorySwapchainInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemorySwapchainInfoKHR.html)
- Extending [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html):

  - [VkImageSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageSwapchainCreateInfoKHR.html)
- Extending [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html):

  - [VkDeviceGroupPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentInfoKHR.html)
- Extending [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html):

  - [VkDeviceGroupSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupSwapchainCreateInfoKHR.html)

## New Enums

- [VkSwapchainCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html)

If [Vulkan Version 1.1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.1) is supported:

- [VkDeviceGroupPresentModeFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagBitsKHR.html)

## New Bitmasks

- [VkSwapchainCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagsKHR.html)

If [Vulkan Version 1.1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.1) is supported:

- [VkDeviceGroupPresentModeFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupPresentModeFlagsKHR.html)

## New Enum Constants

- `VK_KHR_SWAPCHAIN_EXTENSION_NAME`
- `VK_KHR_SWAPCHAIN_SPEC_VERSION`
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_PRESENT\_SRC\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_SWAPCHAIN\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_OUT\_OF\_DATE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
  - [VK\_SUBOPTIMAL\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PRESENT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SWAPCHAIN\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

If [Vulkan Version 1.1](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#versions-1.1) is supported:

- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_ACQUIRE\_NEXT\_IMAGE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_IMAGE\_MEMORY\_SWAPCHAIN\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_PRESENT\_CAPABILITIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_PRESENT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_DEVICE\_GROUP\_SWAPCHAIN\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_IMAGE\_SWAPCHAIN\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSwapchainCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html):

  - [VK\_SWAPCHAIN\_CREATE\_PROTECTED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html)
  - [VK\_SWAPCHAIN\_CREATE\_SPLIT\_INSTANCE\_BIND\_REGIONS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html)

## Examples

> The example code for the `VK_KHR_surface` and `VK_KHR_swapchain` extensions was removed from the appendix after revision 1.0.29. This WSI example code was ported to the cube demo that is shipped with the official Khronos SDK, and is being kept up-to-date in that location (see: [https://github.com/KhronosGroup/Vulkan-Tools/blob/main/cube/cube.c](https://github.com/KhronosGroup/Vulkan-Tools/blob/main/cube/cube.c)).
