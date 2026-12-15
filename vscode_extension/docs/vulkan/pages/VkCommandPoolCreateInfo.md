[**VkCommandPoolCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateInfo.html) — Structure specifying parameters of a newly created command pool

The `VkCommandPoolCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkCommandPoolCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkCommandPoolCreateFlags flags;
    uint32_t queueFamilyIndex;
} VkCommandPoolCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkCommandPoolCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateFlagBits.html) indicating usage behavior for the pool and command buffers allocated from it.
- `queueFamilyIndex` designates a queue family as described in section [Queue Family Properties](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-queueprops). All command buffers allocated from this command pool **must** be submitted on queues from the same queue family.

### Valid Usage

- If the [`protectedMemory`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-protectedMemory) feature is not enabled, the [VK\_COMMAND\_POOL\_CREATE\_PROTECTED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateFlagBits.html) bit of `flags` **must** not be set
- If the `pNext` chain includes a [VkDataGraphProcessingEngineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphProcessingEngineCreateInfoARM.html) structure, then `queueFamilyIndex` **must** designate a queue family that supports [VK\_QUEUE\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html)
- If the `pNext` chain includes a [VkDataGraphProcessingEngineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphProcessingEngineCreateInfoARM.html) structure, each member of `pProcessingEngines` **must** be identical to [VkQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFamilyDataGraphPropertiesARM.html)::`engine` retrieved from [vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM.html) with `queueFamilyIndex` and the `physicalDevice` that was used to create `device`
- If `queueFamilyIndex` designates a queue family that supports [VK\_QUEUE\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) and enumerates a foreign engine through [vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyDataGraphPropertiesARM.html) with type [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_NEURAL\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html) or [VK\_PHYSICAL\_DEVICE\_DATA\_GRAPH\_PROCESSING\_ENGINE\_TYPE\_COMPUTE\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineTypeARM.html), the `pNext` chain **must** include [VkDataGraphProcessingEngineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphProcessingEngineCreateInfoARM.html) with [VkPhysicalDeviceDataGraphProcessingEngineARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDataGraphProcessingEngineARM.html)::`isForeign` set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) for all elements of `pProcessingEngines`

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCommandPoolCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPoolCreateFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateCommandPool.html)
