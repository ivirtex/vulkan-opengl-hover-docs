[**VkExternalComputeQueueCreateInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueCreateInfoNV.html) — Structure specifying configuration parameters for external compute queue creation

The `VkExternalComputeQueueCreateInfoNV` structure is defined as:

```c
// Provided by VK_NV_external_compute_queue
typedef struct VkExternalComputeQueueCreateInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkQueue preferredQueue;
} VkExternalComputeQueueCreateInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `preferredQueue` is a `VkQueue` supporting graphics commands.

## Description

When creating a `VkExternalComputeQueueNV`, the `preferredQueue` field is a strong scheduling hint as to which `VkQueue` Vulkan graphics workloads will be submitted to with the expectation that execution will overlap with execution of work submitted by the external API.

## See Also

[VK\_NV\_external\_compute\_queue](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_external_compute_queue.html), [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateExternalComputeQueueNV.html)
