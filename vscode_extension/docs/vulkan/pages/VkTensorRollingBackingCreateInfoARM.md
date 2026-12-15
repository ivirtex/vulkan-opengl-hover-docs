[**VkTensorRollingBackingCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorRollingBackingCreateInfoARM.html) — Structure specifying the parameters of a newly created tensor object with rolling backing

To create a tensor for which only a rolling window is backed by memory, add a [VkTensorRollingBackingCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorRollingBackingCreateInfoARM.html) structure to the `pNext` chain of the [VkTensorCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorCreateInfoARM.html) structure.

The [VkTensorRollingBackingCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorRollingBackingCreateInfoARM.html) structure is defined as:

```c
// Provided by VK_ARM_tensor_controls
typedef struct VkTensorRollingBackingCreateInfoARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t wraps[VK_MAX_TENSOR_CREATE_INFO_ROLLING_BACKING_WRAP_COUNT_ARM];
} VkTensorRollingBackingCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `wraps` is an array of [VK\_MAX\_TENSOR\_CREATE\_INFO\_ROLLING\_BACKING\_WRAP\_COUNT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MAX_TENSOR_CREATE_INFO_ROLLING_BACKING_WRAP_COUNT_ARM.html) 32-bit integers specifying the size of the rolling window for the tensor along each of its dimensions.

### Rolling backing common parameters

Valid values for some rolling backing creation parameters are calculated from others that are a function of tensor creation parameters. To improve the readability of Valid Usage rules for [VkTensorRollingBackingCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorRollingBackingCreateInfoARM.html), these latter values are defined once in this inset.

- Let uint32\_t `brickOuterSize` define the size of a brick along its outermost dimension.

  - If [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`tiling` is [VK\_TENSOR\_TILING\_BRICK\_16\_WIDE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html), then `brickOuterSize` = 16.
  - If [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`tiling` is [VK\_TENSOR\_TILING\_BRICK\_8\_WIDE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html), then `brickOuterSize` = 8.
  - If [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`tiling` is [VK\_TENSOR\_TILING\_BRICK\_4\_WIDE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html), then `brickOuterSize` = 4.
  - Otherwise, `brickOuterSize` = 1.
- Let uint32\_t `elementSize` define the size of individual elements of the tensor.

### Valid Usage

- For each i where i &lt; [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`dimensionCount`, `wraps`\[i] **must** be less than or equal to [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`pDimensions`\[i]
- For each i where i &lt; [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`dimensionCount`, `wraps`\[i] **must** either be equal to [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`pDimensions`\[i] or **must** be less than 2^16
- For each i where i &lt; [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`dimensionCount`, if `wraps`\[i] is not equal to [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`pDimensions`\[i] and one element `wraps`\[j] with j &lt; i is not a power of two, then `wraps`\[i] **must** be a power of two
- If [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`dimensionCount` is greater than 1, then `wraps`\[`dimensionCount` - 2] **must** be a multiple of `brickOuterSize` or **must** be equal to [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`pDimensions`\[`dimensionCount` - 2]
- If `brickOuterSize` is not equal to 1, then `wraps`\[`dimensionCount` - 1] **must** be a multiple of 64 / `brickOuterSize` / `elementSize` or be equal to [VkTensorDescriptionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorDescriptionARM.html)::`pDimensions`\[`dimensionCount` - 1]

## See Also

[VK\_ARM\_tensor\_controls](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensor_controls.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
