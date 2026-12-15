[**vkDisplayPowerControlEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDisplayPowerControlEXT.html) — Set the power state of a display

To set the power state of a display, call:

```c
// Provided by VK_EXT_display_control
VkResult vkDisplayPowerControlEXT(
    VkDevice device,
    VkDisplayKHR display,
    const VkDisplayPowerInfoEXT* pDisplayPowerInfo);
```

## Parameters

- `device` is a logical device associated with `display`.
- `display` is the display whose power state is modified.
- `pDisplayPowerInfo` is a pointer to a [VkDisplayPowerInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerInfoEXT.html) structure specifying the new power state of `display`.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_OUT_OF_HOST_MEMORY`, `VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_display\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_control.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html), [VkDisplayPowerInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerInfoEXT.html)
