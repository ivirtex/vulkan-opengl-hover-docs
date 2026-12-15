[**vkReleaseDisplayEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkReleaseDisplayEXT.html) — Release access to an acquired VkDisplayKHR

To release a previously acquired display, call:

```c
// Provided by VK_EXT_direct_mode_display
VkResult vkReleaseDisplayEXT(
    VkPhysicalDevice physicalDevice,
    VkDisplayKHR display);
```

## Parameters

- `physicalDevice` is the physical device the display is on.
- `display` is the display to release control of.

### Return Codes

On success, this command returns

`VK_SUCCESS`

On failure, this command returns

`VK_ERROR_UNKNOWN`, `VK_ERROR_VALIDATION_FAILED`

## See Also

[VK\_EXT\_direct\_mode\_display](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_direct_mode_display.html), [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html)
