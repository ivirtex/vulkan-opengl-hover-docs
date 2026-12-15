[**VkTensorDependencyInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDependencyInfoARM.html) — Structure specifying tensor dependency information for a synchronization command

The `VkTensorDependencyInfoARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkTensorDependencyInfoARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t tensorMemoryBarrierCount;
    const VkTensorMemoryBarrierARM* pTensorMemoryBarriers;
} VkTensorDependencyInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `tensorMemoryBarrierCount` is the length of the `pTensorMemoryBarriers` array.
- `pTensorMemoryBarriers` is a pointer to an array of [VkTensorMemoryBarrierARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorMemoryBarrierARM.html) structures defining memory dependencies between tensors.

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTensorMemoryBarrierARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorMemoryBarrierARM.html)
