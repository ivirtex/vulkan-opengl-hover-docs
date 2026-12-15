[**VK_NV_external_compute_queue**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_compute_queue.html) — device extension

## Description

This extension gives applications the ability to join compatible external compute APIs to a `VkDevice`. In this way, the extension allows an application to achieve simultaneous execution between work submitted from these compatible external APIs and work that has been submitted through the Vulkan API.

At device creation time, an application **must** supply a [VkExternalComputeQueueDeviceCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueDeviceCreateInfoNV.html). This communicates to the implementation the maximum number of external queues that the application **can** create at once. This information **may** be used by the implementation to aid in decisions made during device creation.

After device creation, the function [vkCreateExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateExternalComputeQueueNV.html) is used by an application to create a new `VkExternalComputeQueueNV` object. The `VkExternalComputeQueueNV` object holds information and reserves resources necessary for a compatible external API to be able to join a `VkDevice`. This information can be queried through the [vkGetExternalComputeQueueDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExternalComputeQueueDataNV.html) function, returning an opaque blob of data which can be passed to compatible external APIs. The application **must** finally call [vkDestroyExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyExternalComputeQueueNV.html) when it is done in order to release the reserved resources.

This extension introduces a new properties structure, [VkPhysicalDeviceExternalComputeQueuePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalComputeQueuePropertiesNV.html), which can be queried through [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html). The structure provides information on functional limits to the extension as well as a way of querying the size of the application allocated memory which **must** be passed to the [vkGetExternalComputeQueueDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExternalComputeQueueDataNV.html) function.

When creating a `VkExternalComputeQueueNV` through [vkCreateExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateExternalComputeQueueNV.html), the [VkExternalComputeQueueCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueCreateInfoNV.html) structure requires an application to supply a `VkQueue` to aid in external compute queue creation. The supplied `VkQueue` is a strong scheduling hint about which queue it expects to submit graphics workloads to and with which it expects simultaneous execution of compute workloads submitted through the external API.

## New Object Types

- [VkExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueNV.html)

## New Commands

- [vkCreateExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateExternalComputeQueueNV.html)
- [vkDestroyExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyExternalComputeQueueNV.html)
- [vkGetExternalComputeQueueDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExternalComputeQueueDataNV.html)

## New Structures

- [VkExternalComputeQueueCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueCreateInfoNV.html)
- [VkExternalComputeQueueDataParamsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueDataParamsNV.html)
- Extending [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkExternalComputeQueueDeviceCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueDeviceCreateInfoNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceExternalComputeQueuePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalComputeQueuePropertiesNV.html)

## New Enum Constants

- `VK_NV_EXTERNAL_COMPUTE_QUEUE_EXTENSION_NAME`
- `VK_NV_EXTERNAL_COMPUTE_QUEUE_SPEC_VERSION`
- Extending [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html):

  - [VK\_OBJECT\_TYPE\_EXTERNAL\_COMPUTE\_QUEUE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_COMPUTE\_QUEUE\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_COMPUTE\_QUEUE\_DATA\_PARAMS\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_EXTERNAL\_COMPUTE\_QUEUE\_DEVICE\_CREATE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_EXTERNAL\_COMPUTE\_QUEUE\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

> While the external queue is now a part of a `VkDevice`, idling the device through [vkDeviceWaitIdle](https://docs.vulkan.org/refpages/latest/refpages/source/vkDeviceWaitIdle.html) does not wait for the external queue. Draining the work on an external queue **must** be done through its own external API. External queues **must** be idled before destroying the associated `VkDevice`.

> In general, synchronization and resource sharing between the external API and Vulkan must still be accomplished via existing cross-API interop mechanisms.
