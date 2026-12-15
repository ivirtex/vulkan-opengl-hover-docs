[**VkTensorFormatPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorFormatPropertiesARM.html) — Structure specifying properties of a format used to describe tensor elements

The [VkTensorFormatPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorFormatPropertiesARM.html) structure describes properties of a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) when that format is used to describe tensor elements. These properties, like those of [VkFormatProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatProperties2.html), are independent of any particular tensor.

The [VkTensorFormatPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorFormatPropertiesARM.html) structure is defined as:

```c
// Provided by VK_ARM_tensors
typedef struct VkTensorFormatPropertiesARM {
    VkStructureType sType;
    void* pNext;
    VkFormatFeatureFlags2 optimalTilingTensorFeatures;
    VkFormatFeatureFlags2 linearTilingTensorFeatures;
} VkTensorFormatPropertiesARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `linearTilingTensorFeatures` is a bitmask of [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html) specifying features supported by tensors created with a `tiling` parameter of [VK\_TENSOR\_TILING\_LINEAR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html).
- `optimalTilingTensorFeatures` is a bitmask of [VkFormatFeatureFlagBits2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits2.html) specifying features supported by tensors created with a `tiling` parameter of [VK\_TENSOR\_TILING\_OPTIMAL\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorTilingARM.html).

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkFormatFeatureFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlags2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
