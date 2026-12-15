[**VkDeviceDiagnosticsConfigFlagBitsNV**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigFlagBitsNV.html) — Bitmask specifying diagnostics flags

Bits which **can** be set in [VkDeviceDiagnosticsConfigCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigCreateInfoNV.html)::`flags` include:

```c
// Provided by VK_NV_device_diagnostics_config
typedef enum VkDeviceDiagnosticsConfigFlagBitsNV {
    VK_DEVICE_DIAGNOSTICS_CONFIG_ENABLE_SHADER_DEBUG_INFO_BIT_NV = 0x00000001,
    VK_DEVICE_DIAGNOSTICS_CONFIG_ENABLE_RESOURCE_TRACKING_BIT_NV = 0x00000002,
    VK_DEVICE_DIAGNOSTICS_CONFIG_ENABLE_AUTOMATIC_CHECKPOINTS_BIT_NV = 0x00000004,
    VK_DEVICE_DIAGNOSTICS_CONFIG_ENABLE_SHADER_ERROR_REPORTING_BIT_NV = 0x00000008,
} VkDeviceDiagnosticsConfigFlagBitsNV;
```

## Description

- [VK\_DEVICE\_DIAGNOSTICS\_CONFIG\_ENABLE\_SHADER\_DEBUG\_INFO\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigFlagBitsNV.html) enables the generation of debug information for shaders.
- [VK\_DEVICE\_DIAGNOSTICS\_CONFIG\_ENABLE\_RESOURCE\_TRACKING\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigFlagBitsNV.html) enables driver side tracking of resources (images, buffers, etc.) used to augment the device fault information.
- [VK\_DEVICE\_DIAGNOSTICS\_CONFIG\_ENABLE\_AUTOMATIC\_CHECKPOINTS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigFlagBitsNV.html) enables automatic insertion of [diagnostic checkpoints](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#device-diagnostic-checkpoints) for draw calls, dispatches, trace rays, and copies. The CPU call stack at the time of the command will be associated as the marker data for the automatically inserted checkpoints.
- [VK\_DEVICE\_DIAGNOSTICS\_CONFIG\_ENABLE\_SHADER\_ERROR\_REPORTING\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigFlagBitsNV.html) enables shader error reporting.

## See Also

[VK\_NV\_device\_diagnostics\_config](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_device_diagnostics_config.html), [VkDeviceDiagnosticsConfigFlagsNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceDiagnosticsConfigFlagsNV.html)
