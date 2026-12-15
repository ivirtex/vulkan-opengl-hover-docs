[**VkCheckpointData2NV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCheckpointData2NV.html) — Return structure for command buffer checkpoint data

The [VkCheckpointData2NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCheckpointData2NV.html) structure is defined as:

```c
// Provided by VK_NV_device_diagnostic_checkpoints with VK_VERSION_1_3 or VK_KHR_synchronization2
typedef struct VkCheckpointData2NV {
    VkStructureType sType;
    void* pNext;
    VkPipelineStageFlags2 stage;
    void* pCheckpointMarker;
} VkCheckpointData2NV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stage` indicates a single pipeline stage which the checkpoint marker data refers to.
- `pCheckpointMarker` contains the value of the last checkpoint marker executed in the stage that `stage` refers to.

## Description

The stages at which a checkpoint marker **can** be executed are implementation-defined and **can** be queried by calling [vkGetPhysicalDeviceQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyProperties2.html).

## See Also

[VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html), [VK\_NV\_device\_diagnostic\_checkpoints](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_diagnostic_checkpoints.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetQueueCheckpointData2NV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueCheckpointData2NV.html)
