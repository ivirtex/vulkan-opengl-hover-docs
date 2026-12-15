[**VK_KHR_vulkan_memory_model**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_vulkan_memory_model.html) — device extension

## Description

The [VK\_KHR\_vulkan\_memory\_model](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_vulkan_memory_model.html) extension allows use of the features guarded by the `VulkanMemoryModel`, `VulkanMemoryModelDeviceScope`, and `VulkanMemoryModelAvailabilityVisibilityChains` capabilities in shader modules. The [Vulkan Memory Model](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-model) formally defines how to synchronize memory accesses to the same memory locations performed by multiple shader invocations.

> Version 3 of the spec added a member (`vulkanMemoryModelAvailabilityVisibilityChains`) to [VkPhysicalDeviceVulkanMemoryModelFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkanMemoryModelFeaturesKHR.html), which is an incompatible change from version 2.

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2, with the KHR suffix omitted. However, if Vulkan 1.2 is supported and this extension is not, the `vulkanMemoryModel` capability is optional. The original type, enum, and command names are still available as aliases of the core functionality.

## Promotion to Vulkan 1.3

If Vulkan 1.3 is supported, support for the `vulkanMemoryModel` and `vulkanMemoryModelDeviceScope` capabilities is required.

## New Structures

- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceVulkanMemoryModelFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkanMemoryModelFeaturesKHR.html)

## New Enum Constants

- `VK_KHR_VULKAN_MEMORY_MODEL_EXTENSION_NAME`
- `VK_KHR_VULKAN_MEMORY_MODEL_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_VULKAN\_MEMORY\_MODEL\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## New SPIR-V Capabilities

- [`VulkanMemoryModelKHR`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-capabilities-table-VulkanMemoryModel)
