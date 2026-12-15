[**VK_EXT_global_priority**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_global_priority.html) — device extension

## Description

In Vulkan, users can specify device-scope queue priorities. In some cases it may be useful to extend this concept to a system-wide scope. This extension provides a mechanism for callers to set their system-wide priority. The default queue priority is [VK\_QUEUE\_GLOBAL\_PRIORITY\_MEDIUM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html).

The driver implementation will attempt to skew hardware resource allocation in favor of the higher-priority task. Therefore, higher-priority work may retain similar latency and throughput characteristics even if the system is congested with lower priority work.

The global priority level of a queue shall take precedence over the per-process queue priority (`VkDeviceQueueCreateInfo`::`pQueuePriorities`).

Abuse of this feature may result in starving the rest of the system from hardware resources. Therefore, the driver implementation may deny requests to acquire a priority above the default priority ([VK\_QUEUE\_GLOBAL\_PRIORITY\_MEDIUM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)) if the caller does not have sufficient privileges. In this scenario [VK\_ERROR\_NOT\_PERMITTED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.

The driver implementation may fail the queue allocation request if resources required to complete the operation have been exhausted (either by the same process or a different process). In this scenario [VK\_ERROR\_INITIALIZATION\_FAILED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) is returned.

## New Structures

- Extending [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html):

  - [VkDeviceQueueGlobalPriorityCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueGlobalPriorityCreateInfoEXT.html)

## New Enums

- [VkQueueGlobalPriorityEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)

## New Enum Constants

- `VK_EXT_GLOBAL_PRIORITY_EXTENSION_NAME`
- `VK_EXT_GLOBAL_PRIORITY_SPEC_VERSION`
- Extending [VkQueueGlobalPriority](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriority.html):

  - [VK\_QUEUE\_GLOBAL\_PRIORITY\_HIGH\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)
  - [VK\_QUEUE\_GLOBAL\_PRIORITY\_LOW\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)
  - [VK\_QUEUE\_GLOBAL\_PRIORITY\_MEDIUM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)
  - [VK\_QUEUE\_GLOBAL\_PRIORITY\_REALTIME\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueGlobalPriorityEXT.html)
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_NOT\_PERMITTED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_DEVICE\_QUEUE\_GLOBAL\_PRIORITY\_CREATE\_INFO\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
