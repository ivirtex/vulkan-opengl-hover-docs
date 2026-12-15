[**vkDebugMarkerSetObjectTagEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDebugMarkerSetObjectTagEXT.html) — Attach arbitrary data to an object

In addition to setting a name for an object, debugging and validation layers may have uses for additional binary data on a per-object basis that has no other place in the Vulkan API. For example, a `VkShaderModule` could have additional debugging data attached to it to aid in offline shader tracing. To attach data to an object, call:

```c
// Provided by VK_EXT_debug_marker
VkResult vkDebugMarkerSetObjectTagEXT(
    VkDevice device,
    const VkDebugMarkerObjectTagInfoEXT* pTagInfo);
```

## Parameters

- `device` is the device that created the object.
- `pTagInfo` is a pointer to a [VkDebugMarkerObjectTagInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugMarkerObjectTagInfoEXT.html) structure specifying the parameters of the tag to attach to the object.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_DEVICE_MEMORY`, `VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_debug\_marker](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_debug_marker.html), [VkDebugMarkerObjectTagInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugMarkerObjectTagInfoEXT.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html)
