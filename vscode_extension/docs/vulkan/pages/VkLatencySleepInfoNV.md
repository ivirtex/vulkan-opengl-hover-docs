[**VkLatencySleepInfoNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkLatencySleepInfoNV.html) — Structure specifying the parameters of vkLatencySleepNV

The `VkLatencySleepInfoNV` structure is defined as:

```c
// Provided by VK_NV_low_latency2
typedef struct VkLatencySleepInfoNV {
    VkStructureType sType;
    const void* pNext;
    VkSemaphore signalSemaphore;
    uint64_t value;
} VkLatencySleepInfoNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `signalSemaphore` is a semaphore that is signaled to indicate that the application **should** resume input sampling work.
- `value` is the value that `signalSemaphore` is set to for resuming sampling work.

### Valid Usage

- `signalSemaphore` **must** be a timeline semaphore

## See Also

[VK\_NV\_low\_latency2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_low_latency2.html), [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkLatencySleepNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkLatencySleepNV.html)
