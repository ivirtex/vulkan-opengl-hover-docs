[**VK_KHR_global_priority**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_global_priority.html) — device extension

## Description

In Vulkan, users can specify device-scope queue priorities. In some cases it may be useful to extend this concept to a system-wide scope. This device extension allows applications to query the global queue priorities supported by a queue family, and then set a priority when creating queues. The default queue priority is [VK\_QUEUE\_GLOBAL\_PRIORITY\_MEDIUM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html).

Implementations can report which global priority levels are treated differently by the implementation. It is intended primarily for use in system integration along with certain platform-specific priority enforcement rules.

The driver implementation will attempt to skew hardware resource allocation in favor of the higher-priority task. Therefore, higher-priority work may retain similar latency and throughput characteristics even if the system is congested with lower priority work.

The global priority level of a queue shall take precedence over the per-process queue priority (`VkDeviceQueueCreateInfo`::`pQueuePriorities`).

Abuse of this feature may result in starving the rest of the system from hardware resources. Therefore, the driver implementation may deny requests to acquire a priority above the default priority ([VK\_QUEUE\_GLOBAL\_PRIORITY\_MEDIUM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)) if the caller does not have sufficient privileges. In this scenario [VK\_ERROR\_NOT\_PERMITTED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.

The driver implementation may fail the queue allocation request if resources required to complete the operation have been exhausted (either by the same process or a different process). In this scenario [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.

## New Structures

- Extending [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html):

  - [VkDeviceQueueGlobalPriorityCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueGlobalPriorityCreateInfoKHR.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceGlobalPriorityQueryFeaturesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGlobalPriorityQueryFeaturesKHR.html)
- Extending [VkQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyProperties2.html):

  - [VkQueueFamilyGlobalPriorityPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyGlobalPriorityPropertiesKHR.html)

## New Enums

- [VkQueueGlobalPriorityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityKHR.html)

## New Enum Constants

- `VK_KHR_GLOBAL_PRIORITY_EXTENSION_NAME`
- `VK_KHR_GLOBAL_PRIORITY_SPEC_VERSION`
- [VK\_MAX\_GLOBAL\_PRIORITY\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_GLOBAL_PRIORITY_SIZE_KHR.html)
- Extending [VkQueueGlobalPriority](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriority.html):

  - [VK\_QUEUE\_GLOBAL\_PRIORITY\_HIGH\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)
  - [VK\_QUEUE\_GLOBAL\_PRIORITY\_LOW\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)
  - [VK\_QUEUE\_GLOBAL\_PRIORITY\_MEDIUM\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)
  - [VK\_QUEUE\_GLOBAL\_PRIORITY\_REALTIME\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_NOT\_PERMITTED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DEVICE\_QUEUE\_GLOBAL\_PRIORITY\_CREATE\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_GLOBAL\_PRIORITY\_QUERY\_FEATURES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_QUEUE\_FAMILY\_GLOBAL\_PRIORITY\_PROPERTIES\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

## Promotion to Vulkan 1.4

Functionality in this extension is included in core Vulkan 1.4 with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.
