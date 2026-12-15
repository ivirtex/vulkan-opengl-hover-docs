[**VkCheckpointDataNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCheckpointDataNV.html) — Return structure for command buffer checkpoint data

The [VkCheckpointDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCheckpointDataNV.html) structure is defined as:

```c
// Provided by VK_NV_device_diagnostic_checkpoints
typedef struct VkCheckpointDataNV {
    VkStructureType sType;
    void* pNext;
    VkPipelineStageFlagBits stage;
    void* pCheckpointMarker;
} VkCheckpointDataNV;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `stage` is a [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) value specifying which pipeline stage the checkpoint marker data refers to.
- `pCheckpointMarker` contains the value of the last checkpoint marker executed in the stage that `stage` refers to.

## Description

The stages at which a checkpoint marker **can** be executed are implementation-defined and **can** be queried by calling [vkGetPhysicalDeviceQueueFamilyProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceQueueFamilyProperties2.html).

## See Also

[VK\_NV\_device\_diagnostic\_checkpoints](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_diagnostic_checkpoints.html), [VkPipelineStageFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetQueueCheckpointDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetQueueCheckpointDataNV.html)
