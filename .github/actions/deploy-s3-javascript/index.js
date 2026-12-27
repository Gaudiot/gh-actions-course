import * as core from '@actions/core'
import * as github from '@actions/github'
import * as exec from '@actions/exec'

function run(){
    const bucket = core.getInput("bucket", {required: true})
    const bucketRegion = core.getInput("bucket-region", {required: true})
    const distFolder = core.getInput("dist-folder", {required: true})

    exec.exec(`echo "bucket is ${bucket} and region ${bucketRegion}"`)

    core.notice("Hello World!")
}

run();