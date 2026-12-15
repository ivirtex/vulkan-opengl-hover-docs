[**VK_KHR_shared_presentable_image**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shared_presentable_image.html) — device extension

## Description

This extension extends `VK_KHR_swapchain` to enable creation of a shared presentable image. This allows the application to use the image while the presention engine is accessing it, in order to reduce the latency between rendering and presentation.

## New Commands

- [vkGetSwapchainStatusKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSwapchainStatusKHR.html)

## New Structures

- Extending [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html):

  - [VkSharedPresentSurfaceCapabilitiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSharedPresentSurfaceCapabilitiesKHR.html)

## New Enum Constants

- `VK_KHR_SHARED_PRESENTABLE_IMAGE_EXTENSION_NAME`
- `VK_KHR_SHARED_PRESENTABLE_IMAGE_SPEC_VERSION`
- Extending [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html):

  - [VK\_IMAGE\_LAYOUT\_SHARED\_PRESENT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html)
- Extending [VkPresentModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html):

  - [VK\_PRESENT\_MODE\_SHARED\_CONTINUOUS\_REFRESH\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html)
  - [VK\_PRESENT\_MODE\_SHARED\_DEMAND\_REFRESH\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentModeKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_SHARED\_PRESENT\_SURFACE\_CAPABILITIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
