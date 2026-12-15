[**VkPhysicalDeviceShaderMultipleWaitQueuesPropertiesQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceShaderMultipleWaitQueuesPropertiesQCOM.html) — Structure describing shader multiple wait queues properties that can be supported by an implementation

The `VkPhysicalDeviceShaderMultipleWaitQueuesPropertiesQCOM` structure is defined as:

```c
// Provided by VK_QCOM_shader_multiple_wait_queues
typedef struct VkPhysicalDeviceShaderMultipleWaitQueuesPropertiesQCOM {
    VkStructureType sType;
    void* pNext;
    uint32_t maxShaderWaitQueues;
} VkPhysicalDeviceShaderMultipleWaitQueuesPropertiesQCOM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxShaderWaitQueues` is the maximum number of wait queues that **can** be set for a `MultipleWaitQueuesQCOM` loop control hint.

## Description

If the `VkPhysicalDeviceShaderMultipleWaitQueuesPropertiesQCOM` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_QCOM\_shader\_multiple\_wait\_queues](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_shader_multiple_wait_queues.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
