[**VkBindDataGraphPipelineSessionMemoryInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDataGraphPipelineSessionMemoryInfoARM.html) — Structure describing how to bind a data graph pipeline session to memory

The `VkBindDataGraphPipelineSessionMemoryInfoARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph
typedef struct VkBindDataGraphPipelineSessionMemoryInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkDataGraphPipelineSessionARM session;
    VkDataGraphPipelineSessionBindPointARM bindPoint;
    uint32_t objectIndex;
    VkDeviceMemory memory;
    VkDeviceSize memoryOffset;
} VkBindDataGraphPipelineSessionMemoryInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `session` is the data graph pipeline session to be attached to memory.
- `bindPoint` is the data graph pipeline session bind point to which `memory` is to be attached.
- `objectIndex` is the index of the object for `bindPoint` at which `memory` is to be attached.
- `memory` is a [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) object describing the device memory to attach.
- `memoryOffset` is the start offset of the region of `memory` which is to be bound to the data graph pipeline session.

## Description

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindDataGraphPipelineSessionMemoryInfoARM.html#_description)

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineSessionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionARM.html), [VkDataGraphPipelineSessionBindPointARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionBindPointARM.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html), [VkDeviceSize](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceSize.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkBindDataGraphPipelineSessionMemoryARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindDataGraphPipelineSessionMemoryARM.html)
