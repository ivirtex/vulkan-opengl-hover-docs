[**VK_KHR_maintenance12**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance12.html) — device extension

## Description

[VK\_KHR\_maintenance12](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance12.html) adds a collection of minor features, none of which would warrant an entire extension of their own.

The new features are as follows:

- Non-uniform indexing of values within a variable with a `PushConstant` storage class.
- Single-aspected depth/stencil blits and resolves
- A dedicated limit for input attachment indices
- `VkDeviceQueueCreateInfo`::`pQueuePriorities` can be `NULL`

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceMaintenance12FeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance12FeaturesKHR.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceMaintenance12PropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance12PropertiesKHR.html)

## New Enum Constants

- `VK_KHR_MAINTENANCE_12_EXTENSION_NAME`
- `VK_KHR_MAINTENANCE_12_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_12\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_MAINTENANCE\_12\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
