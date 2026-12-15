[**VkPhysicalDeviceSchedulingControlsFlagBitsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsFlagBitsARM.html) — Bitmask specifying scheduling controls supported by a physical device

Bits which **can** be set in [VkPhysicalDeviceSchedulingControlsPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsPropertiesARM.html)::`schedulingControlsFlags`, specifying supported scheduling controls, are:

```c
// Provided by VK_ARM_scheduling_controls
// Flag bits for VkPhysicalDeviceSchedulingControlsFlagBitsARM
typedef VkFlags64 VkPhysicalDeviceSchedulingControlsFlagBitsARM;
static const VkPhysicalDeviceSchedulingControlsFlagBitsARM VK_PHYSICAL_DEVICE_SCHEDULING_CONTROLS_SHADER_CORE_COUNT_ARM = 0x00000001ULL;
static const VkPhysicalDeviceSchedulingControlsFlagBitsARM VK_PHYSICAL_DEVICE_SCHEDULING_CONTROLS_DISPATCH_PARAMETERS_ARM = 0x00000002ULL;
```

## Description

- [VK\_PHYSICAL\_DEVICE\_SCHEDULING\_CONTROLS\_SHADER\_CORE\_COUNT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsFlagBitsARM.html) specifies that a [VkDeviceQueueShaderCoreControlCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueShaderCoreControlCreateInfoARM.html) structure **may** be included in the `pNext` chain of a [VkDeviceQueueCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceQueueCreateInfo.html) or [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) structure.
- [VK\_PHYSICAL\_DEVICE\_SCHEDULING\_CONTROLS\_DISPATCH\_PARAMETERS\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsFlagBitsARM.html) specifies that a [vkCmdSetDispatchParametersARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdSetDispatchParametersARM.html) command **may** be recorded in a command buffer and that properties returned in [VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsDispatchParametersPropertiesARM.html) are valid.

## See Also

[VK\_ARM\_scheduling\_controls](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_scheduling_controls.html), [VkPhysicalDeviceSchedulingControlsFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceSchedulingControlsFlagsARM.html)
