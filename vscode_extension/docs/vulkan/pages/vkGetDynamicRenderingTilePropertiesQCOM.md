[**vkGetDynamicRenderingTilePropertiesQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDynamicRenderingTilePropertiesQCOM.html) — Get the properties when using dynamic rendering

To query the tile properties when using dynamic rendering, call:

```c
// Provided by VK_QCOM_tile_properties
VkResult vkGetDynamicRenderingTilePropertiesQCOM(
    VkDevice device,
    const VkRenderingInfo* pRenderingInfo,
    VkTilePropertiesQCOM* pProperties);
```

## Parameters

- `device` is a logical device associated with the render pass.
- `pRenderingInfo` is a pointer to the [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html) structure specifying details of the render pass instance in dynamic rendering.
- `pProperties` is a pointer to a [VkTilePropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTilePropertiesQCOM.html) structure in which the properties are returned.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_QCOM\_tile\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_properties.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html), [VkTilePropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTilePropertiesQCOM.html)
