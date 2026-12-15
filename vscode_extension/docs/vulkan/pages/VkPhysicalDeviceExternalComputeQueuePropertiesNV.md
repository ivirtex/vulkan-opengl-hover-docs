[**VkPhysicalDeviceExternalComputeQueuePropertiesNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalComputeQueuePropertiesNV.html) — Structure specifying hardware specific information and limits for VK_NV_external_compute_queue functionality

The `VkPhysicalDeviceExternalComputeQueuePropertiesNV` structure is defined as:

```c
// Provided by VK_NV_external_compute_queue
typedef struct VkPhysicalDeviceExternalComputeQueuePropertiesNV {
    VkStructureType sType;
    void* pNext;
    uint32_t externalDataSize;
    uint32_t maxExternalQueues;
} VkPhysicalDeviceExternalComputeQueuePropertiesNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `externalDataSize` is the minimum size of the memory allocation that applications **can** pass to [vkGetExternalComputeQueueDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetExternalComputeQueueDataNV.html).
- `maxExternalQueues` is the maximum number of external queues that an application can create.

## See Also

[VK\_NV\_external\_compute\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_compute_queue.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
