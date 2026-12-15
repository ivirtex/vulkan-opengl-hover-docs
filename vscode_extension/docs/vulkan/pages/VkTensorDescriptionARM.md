[**VkTensorDescriptionARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html) — Structure describing a tensor

The `VkTensorDescriptionARM` structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkTensorDescriptionARM {
    VkStructureType sType;
    const void* pNext;
    VkTensorTilingARM tiling;
    VkFormat format;
    uint32_t dimensionCount;
    const int64_t* pDimensions;
    const int64_t* pStrides;
    VkTensorUsageFlagsARM usage;
} VkTensorDescriptionARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `tiling` is a [VkTensorTilingARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html) value specifying the tiling of the tensor.
- `format` is a one component [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) describing the format and type of the data elements that will be contained in the tensor.
- `dimensionCount` is the number of dimensions for the tensor.
- `pDimensions` is a pointer to an array of integers of size `dimensionCount` providing the number of data elements in each dimension.
- `pStrides` is either `NULL` or is an array of size `dimensionCount` providing the strides in bytes for the tensor in each dimension.
- `usage` is a bitmask of [VkTensorUsageFlagBitsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagBitsARM.html) specifying the usage of the tensor.

## Description

When describing a tensor created with [VK\_TENSOR\_TILING\_OPTIMAL\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html), `pStrides` must be equal to `NULL`. When describing a tensor created with [VK\_TENSOR\_TILING\_LINEAR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html), `pStrides` is either an array of size `dimensionCount` or `NULL`.

The formats that **must** be supported for `format` are documented in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-formats-mandatory-features-tensor](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-formats-mandatory-features-tensor).

Each element in the `pStrides` array describes the offset in bytes between increments of the given dimension. For example, `pStrides`\[0] describes the offset between element \[x0,x1,x2,x3] and element \[x0+1,x1,x2,x3]. The `pStrides` array **can** be used to determine whether a tensor is *packed* or not. If `pStrides`\[`dimensionCount`-1] is equal to the size of a tensor element and for each dimension `n` greater than 0 and less than `dimensionCount`, `pStrides`\[n-1] is equal to `pStrides`\[n] * `pDimensions`\[n], then the tensor is a packed tensor. If the [tensorNonPacked](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-tensorNonPacked) feature is not enabled, the tensor **must** be a packed tensor.

When a tensor is created with [VK\_TENSOR\_TILING\_LINEAR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html) and `pStrides` equal to `NULL` the tensor strides are calculated by the Vulkan implementation such that the resulting tensor is a packed tensor.

Expressed as an addressing formula, the starting byte of an element in a 4-dimensional, for example, linear tensor has address:

```c
// Assume (x0,x1,x2,x3) are in units of elements.

address(x0,x1,x2,x3) = x0*pStrides[0] + x1*pStrides[1] + x2*pStrides[2] + x3*pStrides[3]
```

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html#_description)

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkPhysicalDeviceExternalTensorInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalTensorInfoARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html), [VkTensorTilingARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html), [VkTensorUsageFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorUsageFlagsARM.html)
