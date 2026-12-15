[**VkDeviceEventTypeEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventTypeEXT.html) — Events that can occur on a device object

Possible values of [VkDeviceEventInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventInfoEXT.html)::`deviceEvent`, specifying when a fence will be signaled, are:

```c
// Provided by VK_EXT_display_control
typedef enum VkDeviceEventTypeEXT {
    VK_DEVICE_EVENT_TYPE_DISPLAY_HOTPLUG_EXT = 0,
} VkDeviceEventTypeEXT;
```

## Description

- [VK\_DEVICE\_EVENT\_TYPE\_DISPLAY\_HOTPLUG\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventTypeEXT.html) specifies that the fence is signaled when a display is plugged into or unplugged from the specified device. Applications **can** use this notification to determine when they need to re-enumerate the available displays on a device.

## See Also

[VK\_EXT\_display\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_control.html), [VkDeviceEventInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceEventInfoEXT.html)
