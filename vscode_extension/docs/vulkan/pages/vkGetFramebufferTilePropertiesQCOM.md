[**vkGetFramebufferTilePropertiesQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetFramebufferTilePropertiesQCOM.html) — Get tile properties from the attachments in framebuffer

To query the tile properties from the attachments in framebuffer, call:

```c
// Provided by VK_QCOM_tile_properties
VkResult vkGetFramebufferTilePropertiesQCOM(
    VkDevice device,
    VkFramebuffer framebuffer,
    uint32_t* pPropertiesCount,
    VkTilePropertiesQCOM* pProperties);
```

## Parameters

- `device` is a logical device associated with the framebuffer.
- `framebuffer` is a handle of the framebuffer to query.
- `pPropertiesCount` is a pointer to an integer related to the number of tile properties available or queried, as described below.
- `pProperties` is either `NULL` or a pointer to an array of [VkTilePropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTilePropertiesQCOM.html) structures.

## Description

If `pProperties` is `NULL`, then the number of tile properties available is returned in `pPropertiesCount`. Otherwise, `pPropertiesCount` **must** point to a variable set by the application to the number of elements in the `pProperties` array, and on return the variable is overwritten with the number of properties actually written to `pProperties`. If `pPropertiesCount` is less than the number of tile properties available, at most `pPropertiesCount` structures will be written, and [VK\_INCOMPLETE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned instead of [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html), to indicate that not all the available properties were returned.

The number of tile properties available is determined by the number of merged subpasses, and each tile property is associated with a merged subpass. There will be at most as many properties as there are subpasses within the render pass. To obtain the tile properties for a given merged subpass, the `pProperties` array can be indexed using the `postMergeIndex` value provided in [VkRenderPassSubpassFeedbackInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassSubpassFeedbackInfoEXT.html).

### Return Codes

On success, this command returns

`VK_INCOMPLETE`, `VK_SUCCESS`

On failure, this command returns

`VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_QCOM\_tile\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_properties.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkFramebuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebuffer.html), [VkTilePropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTilePropertiesQCOM.html)
