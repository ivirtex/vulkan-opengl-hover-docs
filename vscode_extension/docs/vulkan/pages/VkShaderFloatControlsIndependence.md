[**VkShaderFloatControlsIndependence**](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderFloatControlsIndependence.html) — Bitmask specifying whether, and how, shader float controls can be set separately

Values which **may** be returned in the `denormBehaviorIndependence` and `roundingModeIndependence` fields of `VkPhysicalDeviceFloatControlsProperties` are:

```c
// Provided by VK_VERSION_1_2
typedef enum VkShaderFloatControlsIndependence {
    VK_SHADER_FLOAT_CONTROLS_INDEPENDENCE_32_BIT_ONLY = 0,
    VK_SHADER_FLOAT_CONTROLS_INDEPENDENCE_ALL = 1,
    VK_SHADER_FLOAT_CONTROLS_INDEPENDENCE_NONE = 2,
  // Provided by VK_KHR_shader_float_controls
    VK_SHADER_FLOAT_CONTROLS_INDEPENDENCE_32_BIT_ONLY_KHR = VK_SHADER_FLOAT_CONTROLS_INDEPENDENCE_32_BIT_ONLY,
  // Provided by VK_KHR_shader_float_controls
    VK_SHADER_FLOAT_CONTROLS_INDEPENDENCE_ALL_KHR = VK_SHADER_FLOAT_CONTROLS_INDEPENDENCE_ALL,
  // Provided by VK_KHR_shader_float_controls
    VK_SHADER_FLOAT_CONTROLS_INDEPENDENCE_NONE_KHR = VK_SHADER_FLOAT_CONTROLS_INDEPENDENCE_NONE,
} VkShaderFloatControlsIndependence;
```

```c
// Provided by VK_KHR_shader_float_controls
// Equivalent to VkShaderFloatControlsIndependence
typedef VkShaderFloatControlsIndependence VkShaderFloatControlsIndependenceKHR;
```

## Description

- [VK\_SHADER\_FLOAT\_CONTROLS\_INDEPENDENCE\_32\_BIT\_ONLY](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderFloatControlsIndependenceKHR.html) specifies that shader float controls for 32-bit floating-point **can** be set independently; other bit widths **must** be set identically to each other.
- [VK\_SHADER\_FLOAT\_CONTROLS\_INDEPENDENCE\_ALL](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderFloatControlsIndependenceKHR.html) specifies that shader float controls for all bit widths **can** be set independently.
- [VK\_SHADER\_FLOAT\_CONTROLS\_INDEPENDENCE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderFloatControlsIndependenceKHR.html) specifies that shader float controls for all bit widths **must** be set identically.

## See Also

[VK\_KHR\_shader\_float\_controls](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_shader_float_controls.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkPhysicalDeviceFloatControlsProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFloatControlsProperties.html), [VkPhysicalDeviceVulkan12Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan12Properties.html)
