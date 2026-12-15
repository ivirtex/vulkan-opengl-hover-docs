[**VkTensorExplicitTilingFormatPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorExplicitTilingFormatPropertiesARM.html) — Structure specifying properties of a format used to describe tensor elements with ARM-specific explicit tiling

The [VkTensorExplicitTilingFormatPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorExplicitTilingFormatPropertiesARM.html) structure describes properties of a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) when that format is used to describe tensor elements. These properties, like those of [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html), are independent of any particular tensor.

The [VkTensorExplicitTilingFormatPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorExplicitTilingFormatPropertiesARM.html) structure is defined as:

```c
// Provided by VK_ARM_tensor_controls
typedef struct VkTensorExplicitTilingFormatPropertiesARM {
    VkStructureType sType;
    void* pNext;
    VkFormatFeatureFlags2 brick16TilingTensorFeatures;
    VkFormatFeatureFlags2 brick8TilingTensorFeatures;
    VkFormatFeatureFlags2 brick4TilingTensorFeatures;
    VkFormatFeatureFlags2 blockUTilingTensorFeatures;
    VkFormatFeatureFlags2 blockU64kTilingTensorFeatures;
} VkTensorExplicitTilingFormatPropertiesARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `brick16TilingTensorFeatures` is a bitmask of [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html) specifying features supported by tensors created with a `tiling` parameter of [VK\_TENSOR\_TILING\_BRICK\_16\_WIDE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html).
- `brick8TilingTensorFeatures` is a bitmask of [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html) specifying features supported by tensors created with a `tiling` parameter of [VK\_TENSOR\_TILING\_BRICK\_8\_WIDE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html).
- `brick4TilingTensorFeatures` is a bitmask of [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html) specifying features supported by tensors created with a `tiling` parameter of [VK\_TENSOR\_TILING\_BRICK\_4\_WIDE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html).
- `blockUTilingTensorFeatures` is a bitmask of [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html) specifying features supported by tensors created with a `tiling` parameter of [VK\_TENSOR\_TILING\_BLOCK\_U\_INTERLEAVED\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html).
- `blockU64kTilingTensorFeatures` is a bitmask of [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html) specifying features supported by tensors created with a `tiling` parameter of [VK\_TENSOR\_TILING\_BLOCK\_U\_INTERLEAVED\_64K\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html).

## See Also

[VK\_ARM\_tensor\_controls](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensor_controls.html), [VkFormatFeatureFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
