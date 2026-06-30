// stage 1: freshly defined, nowhere near done
const research = require("researchctl")

module.exports = research.project("CPU/GPU scheduler study v2")
  .experiment("Copy-vs-compute break-even (v2)", e => e
    .id("EXP-002")
    .status("running")
    .expectsArtifact("run_manifest", { required: true }))
    // no .metric(), no .success(), no .testedBy(), no .owner()
