[**VkDisplayEventTypeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayEventTypeEXT.html) — Events that can occur on a display object

Possible values of [VkDisplayEventInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayEventInfoEXT.html)::`displayEvent`, specifying when a fence will be signaled, are:

```c
// Provided by VK_EXT_display_control
typedef enum VkDisplayEventTypeEXT {
    VK_DISPLAY_EVENT_TYPE_FIRST_PIXEL_OUT_EXT = 0,
} VkDisplayEventTypeEXT;
```

## Description

- [VK\_DISPLAY\_EVENT\_TYPE\_FIRST\_PIXEL\_OUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayEventTypeEXT.html) specifies that the fence is signaled when the first pixel of the next display refresh cycle leaves the display engine for the display.

## See Also

[VK\_EXT\_display\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_control.html), [VkDisplayEventInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayEventInfoEXT.html)
