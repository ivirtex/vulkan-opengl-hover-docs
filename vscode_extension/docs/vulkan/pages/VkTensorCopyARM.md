[**VkTensorCopyARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCopyARM.html) — Structure specifying a tensor copy region

The `VkTensorCopyARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkTensorCopyARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t dimensionCount;
    const uint64_t* pSrcOffset;
    const uint64_t* pDstOffset;
    const uint64_t* pExtent;
} VkTensorCopyARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `dimensionCount` is the number of elements in the `pSrcOffset`, `pDstOffset` and `pExtent` arrays.
- `pSrcOffset` is `NULL` or an array of size `dimensionCount` providing an offset into the source tensor. When `pSrcOffset` is `NULL`, the offset into the source tensor is `0` in all dimensions.
- `pDstOffset` is `NULL` or an array of size `dimensionCount` providing an offset into the destination tensor. When `pDstOffset` is `NULL`, the offset into the destination tensor is `0` in all dimensions.
- `pExtent` is `NULL` or an array of size `dimensionCount` providing the number of elements to copy in each dimension. When `pExtent` is `NULL`, the number of elements to copy is taken as the total number of elements in each dimension of the source tensor.

### Valid Usage

- `dimensionCount` **must** be greater than 0 if `pSrcOffset`, `pDstOffset`, or `pExtent` is not `NULL`

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkCopyTensorInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkCopyTensorInfoARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
