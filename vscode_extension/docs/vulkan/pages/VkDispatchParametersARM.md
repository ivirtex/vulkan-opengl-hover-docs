[**VkDispatchParametersARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchParametersARM.html) — Structure specifying parameters that affect dispatch commands

The `VkDispatchParametersARM` structure is defined as:

```c
// Provided by VK_ARM_scheduling_controls
typedef struct VkDispatchParametersARM {
    VkStructureType sType;
    void* pNext;
    uint32_t workGroupBatchSize;
    uint32_t maxQueuedWorkGroupBatches;
    uint32_t maxWarpsPerShaderCore;
} VkDispatchParametersARM;
```

## Members

- `workGroupBatchSize`, if it is not 0, is the number of workgroups in each batch distributed to shader cores. Otherwise, the implementation selects the number of workgroups in each batch.
- `maxQueuedWorkGroupBatches`, if it is not 0, is the maximum number of workgroup batches that shader cores **may** queue. Otherwise, the implementation selects the maximum number of workgroup batches that shader cores **may** queue.
- `maxWarpsPerShaderCore`, if it is not 0, is the maximum number of warps that **may** run concurrently on individual shader cores. Otherwise, the implementation selects the maximum number of warps that **may** run concurrently on individual shader cores.

### Valid Usage

- `maxWarpsPerShaderCore` **must** be less than or equal to [VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM.html)::`schedulingControlsMaxWarpsCount`
- `maxQueuedWorkGroupBatches` **must** be less than or equal to [VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM.html)::`schedulingControlsMaxQueuedBatchesCount`
- `workGroupBatchSize` **must** be less than or equal to [VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM.html)::`schedulingControlsMaxWorkGroupBatchSize`

## See Also

[VK\_ARM\_scheduling\_controls](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_scheduling_controls.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdSetDispatchParametersARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDispatchParametersARM.html)
