[**VkAntiLagModeAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagModeAMD.html) — Set the status of the anti-lag feature

Possible values of [VkAntiLagDataAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagDataAMD.html)::`mode`, specifying the anti-lag status, are:

```c
// Provided by VK_AMD_anti_lag
typedef enum VkAntiLagModeAMD {
    VK_ANTI_LAG_MODE_DRIVER_CONTROL_AMD = 0,
    VK_ANTI_LAG_MODE_ON_AMD = 1,
    VK_ANTI_LAG_MODE_OFF_AMD = 2,
} VkAntiLagModeAMD;
```

## Description

- [VK\_ANTI\_LAG\_MODE\_DRIVER\_CONTROL\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagModeAMD.html) specifies that anti-lag will be enabled or disabled depending on driver settings.
- [VK\_ANTI\_LAG\_MODE\_ON\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagModeAMD.html) specifies that anti-lag will be enabled.
- [VK\_ANTI\_LAG\_MODE\_OFF\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagModeAMD.html) specifies that anti-lag will be disabled.

## See Also

[VK\_AMD\_anti\_lag](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_anti_lag.html), [VkAntiLagDataAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkAntiLagDataAMD.html)
