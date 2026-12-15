[**VK_NV_application_driver_state**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NV_application_driver_state.html) — instance extension

## Description

Modern graphics drivers employ adaptive compilation heuristics, tuning databases (e.g. "profiles"), and runtime caches that evolve over time or differ across systems. While these mechanisms improve performance, they complicate capture/replay workflows: a replayed frame may produce different shaders or performance profiles than the original run, even when API calls are identical.

This extension introduces the ability for a Vulkan implementation to capture and restore an application-specific driver state blob. The blob is opaque and driver-internal, representing state that influences pipeline compilation, shader optimization, caching, and runtime heuristics.

State is captured per-physical-device via [vkGetApplicationDriverStateDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetApplicationDriverStateDataNV.html), and restored per-physical-device via [vkRestoreApplicationDriverStateNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkRestoreApplicationDriverStateNV.html) before device creation. Compatibility is determined by comparing the `driverStateCompatUUID` from [VkPhysicalDeviceApplicationDriverStatePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceApplicationDriverStatePropertiesNV.html).

The intent is to let capture/replay tools reproduce the same driver-side behavior observed during a recorded run, increasing replay determinism and performance consistency.

## New Commands

- [vkGetApplicationDriverStateDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetApplicationDriverStateDataNV.html)
- [vkRestoreApplicationDriverStateNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkRestoreApplicationDriverStateNV.html)

## New Structures

- [VkApplicationDriverStateRestoreInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkApplicationDriverStateRestoreInfoNV.html)
- Extending [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html), [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html):

  - [VkPhysicalDeviceApplicationDriverStateFeaturesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceApplicationDriverStateFeaturesNV.html)
- Extending [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html):

  - [VkPhysicalDeviceApplicationDriverStatePropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceApplicationDriverStatePropertiesNV.html)

## New Enum Constants

- `VK_NV_APPLICATION_DRIVER_STATE_EXTENSION_NAME`
- `VK_NV_APPLICATION_DRIVER_STATE_SPEC_VERSION`
- Extending [VkResult](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html):

  - [VK\_ERROR\_INCOMPATIBLE\_APPLICATION\_DRIVER\_STATE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_APPLICATION\_DRIVER\_STATE\_RESTORE\_INFO\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_APPLICATION\_DRIVER\_STATE\_FEATURES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_PHYSICAL\_DEVICE\_APPLICATION\_DRIVER\_STATE\_PROPERTIES\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
