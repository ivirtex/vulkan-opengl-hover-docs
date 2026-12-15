[**VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM.html) — Structure containing scheduling control dispatch parameters properties of a physical device

The `VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM` structure is defined as:

```c
// Provided by VK_ARM_scheduling_controls
typedef struct VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM {
    VkStructureType sType;
    void* pNext;
    uint32_t schedulingControlsMaxWarpsCount;
    uint32_t schedulingControlsMaxQueuedBatchesCount;
    uint32_t schedulingControlsMaxWorkGroupBatchSize;
} VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM;
```

## Members

- `schedulingControlsMaxWarpsCount` specifies the maximum number of warps that a shader core **can** run concurrently.
- `schedulingControlsMaxQueuedWorkgroupBatchesCount` specifies the maximum number of workgroup batches that a shader core **can** queue.
- `schedulingControlsMaxWorkGroupBatchSize` specifies the maximum size of workgroup batches that **can** be requested using [VkDispatchParametersARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDispatchParametersARM.html)::`workGroupBatchSize`.

## Description

If the `VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

If [VkPhysicalDeviceSchedulingControlsPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsPropertiesARM.html)::`schedulingControlsFlags` does not contain [VK\_PHYSICAL\_DEVICE\_SCHEDULING\_CONTROLS\_DISPATCH\_PARAMETERS\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsFlagBitsARM.html) then `schedulingControlsMaxWarpsCount` and `schedulingControlsMaxQueuedBatchesCount` are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).

## See Also

[VK\_ARM\_scheduling\_controls](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_scheduling_controls.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
