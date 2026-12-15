[**VkCopyTensorInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyTensorInfoARM.html) — Structure specifying a tensor copy operation

The `VkCopyTensorInfoARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkCopyTensorInfoARM {
    VkStructureType sType;
    const void* pNext;
    VkTensorARM srcTensor;
    VkTensorARM dstTensor;
    uint32_t regionCount;
    const VkTensorCopyARM* pRegions;
} VkCopyTensorInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcTensor` is the source tensor.
- `dstTensor` is the destination tensor.
- `regionCount` is the number of regions to copy.
- `pRegions` is a pointer to an array of [VkTensorCopyARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCopyARM.html) structures specifying the regions to copy.

## Description

Each region in `pRegions` describes a region to be copied from the source tensor to a corresponding region of the destination tensor. `srcTensor` and `dstTensor` **can** be the same tensor or alias the same memory.

The formats of `srcTensor` and `dstTensor` **must** be compatible. Formats are compatible if they share the same class, as shown in the [Compatible Formats](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatibility) table.

> editing-note
>
> The valid usage rules restrict copies to copying whole tensors of equal sizes. That is, only a single region can be copied and this region must be the entire tensor. This means the entire tensor must be copied. These restrictions may be relaxed in future extensions.

`vkCmdCopyTensorARM` allows copying between *size-compatible* internal formats.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyTensorInfoARM.html#_description)

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html), [VkTensorCopyARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCopyARM.html), [vkCmdCopyTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyTensorARM.html)
