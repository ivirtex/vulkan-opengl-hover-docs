[**VK_KHR_present_id**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_present_id.html) — device extension

## Description

This device extension allows an application that uses the `VK_KHR_swapchain` extension to provide an identifier for present operations on a swapchain. An application **can** use this to reference specific present operations in other extensions.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDevicePresentIdFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePresentIdFeaturesKHR.html)
- Extending [VkPresentInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentInfoKHR.html):

  - [VkPresentIdKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentIdKHR.html)

## New Enum Constants

- `VK_KHR_PRESENT_ID_EXTENSION_NAME`
- `VK_KHR_PRESENT_ID_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_PRESENT\_ID\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PRESENT\_ID\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
