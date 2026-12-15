[**VkPhysicalDeviceQueuePerfHintFeaturesQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceQueuePerfHintFeaturesQCOM.html) — Structure describing queue perf hint features that can be supported by an implementation

The `VkPhysicalDeviceQueuePerfHintFeaturesQCOM` structure is defined as:

```c
// Provided by VK_QCOM_queue_perf_hint
typedef struct VkPhysicalDeviceQueuePerfHintFeaturesQCOM {
    VkStructureType sType;
    void* pNext;
    VkBool32 queuePerfHint;
} VkPhysicalDeviceQueuePerfHintFeaturesQCOM;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `queuePerfHint` specifies whether the implementation supports setting [queue perf hints](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-perfhint).

## Description

If the `VkPhysicalDeviceQueuePerfHintFeaturesQCOM` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceQueuePerfHintFeaturesQCOM`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_QCOM\_queue\_perf\_hint](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_queue_perf_hint.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
