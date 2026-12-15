[**VkExternalComputeQueueDeviceCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueDeviceCreateInfoNV.html) — Structure specifying information about external compute queues relevant to device creation

The `VkExternalComputeQueueDeviceCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_external_compute_queue
typedef struct VkExternalComputeQueueDeviceCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    uint32_t reservedExternalQueues;
} VkExternalComputeQueueDeviceCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `reservedExternalQueues` is the maximum number of external queues an application **can** create at once. This **must** be less than or equal to the `maxExternalQueues` value reported by [VkPhysicalDeviceExternalComputeQueuePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalComputeQueuePropertiesNV.html).

## See Also

[VK\_NV\_external\_compute\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_compute_queue.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
