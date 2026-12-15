[**vkGetDeviceSubpassShadingMaxWorkgroupSizeHUAWEI**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceSubpassShadingMaxWorkgroupSizeHUAWEI.html) — Query maximum supported subpass shading workgroup size for a give render pass

A subpass shading pipeline’s workgroup size is a 2D vector with number of power-of-two in width and height. The maximum number of width and height is implementation-dependent, and **may** vary for different formats and sample counts of attachments in a render pass.

To query the maximum workgroup size, call:

```c
// Provided by VK_HUAWEI_subpass_shading
VkResult vkGetDeviceSubpassShadingMaxWorkgroupSizeHUAWEI(
    VkDevice device,
    VkRenderPass renderpass,
    VkExtent2D* pMaxWorkgroupSize);
```

## Parameters

- `device` is a handle to a local device object that was used to create the given render pass.
- `renderpass` is a handle to a render pass object describing the environment in which the pipeline will be used. The pipeline **must** only be used with a render pass instance compatible with the one provided. See [Render Pass Compatibility](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-compatibility) for more information.
- `pMaxWorkgroupSize` is a pointer to a [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html) structure.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_SURFACE_LOST_KHR`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_HUAWEI\_subpass\_shading](https://docs.vulkan.org/refpages/latest/refpages/source/VK_HUAWEI_subpass_shading.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html)
