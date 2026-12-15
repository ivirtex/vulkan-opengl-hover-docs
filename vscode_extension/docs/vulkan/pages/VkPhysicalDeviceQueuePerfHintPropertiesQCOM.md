[**VkPhysicalDeviceQueuePerfHintPropertiesQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceQueuePerfHintPropertiesQCOM.html) — Structure describing queue perf hint properties for a physical device

The `VkPhysicalDeviceQueuePerfHintPropertiesQCOM` structure is defined as:

```c
// Provided by VK_QCOM_queue_perf_hint
typedef struct VkPhysicalDeviceQueuePerfHintPropertiesQCOM {
    VkStructureType sType;
    void* pNext;
    VkQueueFlags supportedQueues;
} VkPhysicalDeviceQueuePerfHintPropertiesQCOM;
```

## Members

The members of the `VkPhysicalDeviceQueuePerfHintPropertiesQCOM` structure describe the following:

## Description

- `supportedQueues` is a bitmask of [VkQueueFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlagBits.html) indicating the types of queues on which [setting perf hints](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#devsandqueues-perfhint) are supported.

If the [`queuePerfHint`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-queuePerfHint) feature is supported by `physicalDevice`, `supportedQueues` **must** return at least one supported queue type.

If the `VkPhysicalDeviceQueuePerfHintPropertiesQCOM` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_QCOM\_queue\_perf\_hint](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_queue_perf_hint.html), [VkQueueFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueueFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
