[**VK_NV_present_barrier**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_present_barrier.html) — device extension

## Description

This extension adds support for synchronizing corresponding presentation requests across multiple swapchains using the *present barrier*.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePresentBarrierFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePresentBarrierFeaturesNV.html)
- Extending [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html):

  - [VkSurfaceCapabilitiesPresentBarrierNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesPresentBarrierNV.html)
- Extending [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html):

  - [VkSwapchainPresentBarrierCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainPresentBarrierCreateInfoNV.html)

## New Enum Constants

- `VK_NV_PRESENT_BARRIER_EXTENSION_NAME`
- `VK_NV_PRESENT_BARRIER_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PRESENT\_BARRIER\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SURFACE\_CAPABILITIES\_PRESENT\_BARRIER\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SWAPCHAIN\_PRESENT\_BARRIER\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
