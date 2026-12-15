[**VK_KHR_present_wait2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_present_wait2.html) — device extension

## Description

This device extension allows an application that uses the `VK_KHR_swapchain` extension to wait for present operations to complete. An application can use this to monitor and control the pacing of the application by managing the number of outstanding images yet to be presented.

## New Commands

- [vkWaitForPresent2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitForPresent2KHR.html)

## New Structures

- [VkPresentWait2InfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentWait2InfoKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePresentWait2FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePresentWait2FeaturesKHR.html)
- Extending [VkSurfaceCapabilities2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilities2KHR.html):

  - [VkSurfaceCapabilitiesPresentWait2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceCapabilitiesPresentWait2KHR.html)

## New Enum Constants

- `VK_KHR_PRESENT_WAIT_2_EXTENSION_NAME`
- `VK_KHR_PRESENT_WAIT_2_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PRESENT\_WAIT\_2\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PRESENT\_WAIT\_2\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SURFACE\_CAPABILITIES\_PRESENT\_WAIT\_2\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
- Extending [VkSwapchainCreateFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html):

  - [VK\_SWAPCHAIN\_CREATE\_PRESENT\_WAIT\_2\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateFlagBitsKHR.html)
