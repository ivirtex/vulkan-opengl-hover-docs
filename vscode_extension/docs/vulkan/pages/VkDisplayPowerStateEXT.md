[**VkDisplayPowerStateEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerStateEXT.html) — Possible power states for a display

Possible values of [VkDisplayPowerInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerInfoEXT.html)::`powerState`, specifying the new power state of a display, are:

```c
// Provided by VK_EXT_display_control
typedef enum VkDisplayPowerStateEXT {
    VK_DISPLAY_POWER_STATE_OFF_EXT = 0,
    VK_DISPLAY_POWER_STATE_SUSPEND_EXT = 1,
    VK_DISPLAY_POWER_STATE_ON_EXT = 2,
} VkDisplayPowerStateEXT;
```

## Description

- [VK\_DISPLAY\_POWER\_STATE\_OFF\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerStateEXT.html) specifies that the display is powered down.
- [VK\_DISPLAY\_POWER\_STATE\_SUSPEND\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerStateEXT.html) specifies that the display is put into a low power mode, from which it **may** be able to transition back to [VK\_DISPLAY\_POWER\_STATE\_ON\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerStateEXT.html) more quickly than if it were in [VK\_DISPLAY\_POWER\_STATE\_OFF\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerStateEXT.html). This state **may** be the same as [VK\_DISPLAY\_POWER\_STATE\_OFF\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerStateEXT.html).
- [VK\_DISPLAY\_POWER\_STATE\_ON\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerStateEXT.html) specifies that the display is powered on.

## See Also

[VK\_EXT\_display\_control](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_display_control.html), [VkDisplayPowerInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayPowerInfoEXT.html)
