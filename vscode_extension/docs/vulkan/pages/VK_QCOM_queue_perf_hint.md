[**VK_QCOM_queue_perf_hint**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_queue_perf_hint.html) — device extension

## Description

This extension exposes power constraints to the application, allowing it to provide hints for influencing the device’s clock frequency.

These hints are `VkQueue` state and are persistent across the life of the queue until the app updates or removes the constraint. The kernel combines the constraints across the active queues from all processes to determine the actual clock frequency levels.

## New Commands

- [vkQueueSetPerfHintQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkQueueSetPerfHintQCOM.html)

## New Structures

- [VkPerfHintInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintInfoQCOM.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceQueuePerfHintFeaturesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceQueuePerfHintFeaturesQCOM.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceQueuePerfHintPropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceQueuePerfHintPropertiesQCOM.html)

## New Enums

- [VkPerfHintTypeQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerfHintTypeQCOM.html)

## New Enum Constants

- `VK_QCOM_QUEUE_PERF_HINT_EXTENSION_NAME`
- `VK_QCOM_QUEUE_PERF_HINT_SPEC_VERSION`
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_PERF\_HINT\_INFO\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_QUEUE\_PERF\_HINT\_FEATURES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_QUEUE\_PERF\_HINT\_PROPERTIES\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
