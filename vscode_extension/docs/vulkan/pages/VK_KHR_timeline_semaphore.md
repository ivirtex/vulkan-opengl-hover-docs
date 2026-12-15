[**VK_KHR_timeline_semaphore**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_timeline_semaphore.html) — device extension

## Description

This extension introduces a new type of semaphore that has an integer payload identifying a point in a timeline. Such timeline semaphores support the following operations:

- Host query - A host operation that allows querying the payload of the timeline semaphore.
- Host wait - A host operation that allows a blocking wait for a timeline semaphore to reach a specified value.
- Host signal - A host operation that allows advancing the timeline semaphore to a specified value.
- Device wait - A device operation that allows waiting for a timeline semaphore to reach a specified value.
- Device signal - A device operation that allows advancing the timeline semaphore to a specified value.

## Promotion to Vulkan 1.2

All functionality in this extension is included in core Vulkan 1.2, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Commands

- [vkGetSemaphoreCounterValueKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetSemaphoreCounterValueKHR.html)
- [vkSignalSemaphoreKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkSignalSemaphoreKHR.html)
- [vkWaitSemaphoresKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitSemaphoresKHR.html)

## New Structures

- [VkSemaphoreSignalInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreSignalInfoKHR.html)
- [VkSemaphoreWaitInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitInfoKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceTimelineSemaphoreFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTimelineSemaphoreFeaturesKHR.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceTimelineSemaphorePropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceTimelineSemaphorePropertiesKHR.html)
- Extending [VkSemaphoreCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreCreateInfo.html), [VkPhysicalDeviceExternalSemaphoreInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalSemaphoreInfo.html):

  - [VkSemaphoreTypeCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeCreateInfoKHR.html)
- Extending [VkSubmitInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubmitInfo.html), [VkBindSparseInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindSparseInfo.html):

  - [VkTimelineSemaphoreSubmitInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkTimelineSemaphoreSubmitInfoKHR.html)

## New Enums

- [VkSemaphoreTypeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)
- [VkSemaphoreWaitFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlagBitsKHR.html)

## New Bitmasks

- [VkSemaphoreWaitFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlagsKHR.html)

## New Enum Constants

- `VK_KHR_TIMELINE_SEMAPHORE_EXTENSION_NAME`
- `VK_KHR_TIMELINE_SEMAPHORE_SPEC_VERSION`
- Extending [VkSemaphoreType](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreType.html):

  - [VK\_SEMAPHORE\_TYPE\_BINARY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)
  - [VK\_SEMAPHORE\_TYPE\_TIMELINE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreTypeKHR.html)
- Extending [VkSemaphoreWaitFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlagBits.html):

  - [VK\_SEMAPHORE\_WAIT\_ANY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphoreWaitFlagBitsKHR.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TIMELINE\_SEMAPHORE\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_TIMELINE\_SEMAPHORE\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SEMAPHORE\_SIGNAL\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SEMAPHORE\_TYPE\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_SEMAPHORE\_WAIT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_TIMELINE\_SEMAPHORE\_SUBMIT\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
