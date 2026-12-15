[**VkComputeOccupancyPriorityParametersNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkComputeOccupancyPriorityParametersNV.html) — Structure specifying compute occupancy priority parameters

The `VkComputeOccupancyPriorityParametersNV` structure is defined as:

```c
// Provided by VK_NV_compute_occupancy_priority
typedef struct VkComputeOccupancyPriorityParametersNV {
    VkStructureType sType;
    const void* pNext;
    float occupancyPriority;
    float occupancyThrottling;
} VkComputeOccupancyPriorityParametersNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `occupancyPriority` is a value specifying the occupancy priority for subsequent compute workloads, with a valid range of \[0.0, 1.0]. A value of 0.0 represents the lowest priority, while a value of 1.0 is the maximum priority. Default priority is specified by a value of 0.5.
- `occupancyThrottling` is a value specifying the level of occupancy throttling applied to subsequent workloads, with a valid range of \[0.0, 1.0]. A value of 0.0 (the default) means no throttling is applied, allowing workloads to use the full available compute capacity. Non-zero values represent increasing levels of throttling, with higher values resulting in more restrictive occupancy limits. A value of 1.0 represents the maximum level of throttling supported by the implementation.

### Valid Usage

- `occupancyPriority` **must** be between `0` and `1`, inclusive
- `occupancyThrottling` **must** be between `0` and `1`, inclusive

## See Also

[VK\_NV\_compute\_occupancy\_priority](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_compute_occupancy_priority.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdSetComputeOccupancyPriorityNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetComputeOccupancyPriorityNV.html)
