[**VkPresentWait2InfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentWait2InfoKHR.html) — Structure describing parameters of a presentation wait

The `VkPresentWait2InfoKHR` structure is defined as:

```c
// Provided by VK_KHR_present_wait2
typedef struct VkPresentWait2InfoKHR {
    VkStructureType sType;
    const void* pNext;
    uint64_t presentId;
    uint64_t timeout;
} VkPresentWait2InfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `presentId` is the presentation presentId to wait for.
- `timeout` is the timeout period in units of nanoseconds. `timeout` is adjusted to the closest value allowed by the implementation-dependent timeout accuracy, which **may** be substantially longer than one nanosecond, and **may** be longer than the requested period.

## See Also

[VK\_KHR\_present\_wait2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_present_wait2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkWaitForPresent2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWaitForPresent2KHR.html)
